package main

import (
	"fmt"
	"sort"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type state int

const (
	stateInit state = iota
	stateInitConfirm
	stateAuth
	stateList
	stateView
	stateDeleteConfirm
)

type item struct {
	id       string
	name     string
	username string
}

func (i item) Title() string       { return i.name }
func (i item) Description() string { return fmt.Sprintf("ID: %s | User: %s", i.id, i.username) }
func (i item) FilterValue() string { return i.name + " " + i.username }

type fieldItem struct {
	label string
	value string
}

func (i fieldItem) Title() string       { return lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true).Render(i.label) }
func (i fieldItem) Description() string { return i.value }
func (i fieldItem) FilterValue() string { return i.label + " " + i.value }

func createFieldList(id Identity, width, height int) list.Model {
	items := []list.Item{
		fieldItem{"ID", id.ID},
		fieldItem{"First Name", id.FirstName},
		fieldItem{"Last Name", id.LastName},
		fieldItem{"Full Name", id.Name},
		fieldItem{"Username", id.Username},
		fieldItem{"Password", id.Password},
		fieldItem{"Email", id.Email},
		fieldItem{"Birthdate", id.Birthdate},
		fieldItem{"Address", id.Address},
		fieldItem{"Phone", id.Phone},
		fieldItem{"Job", id.Job},
		fieldItem{"SSN", id.SSN},
		fieldItem{"CC Provider", id.CreditCard.Provider},
		fieldItem{"CC Number", id.CreditCard.Number},
		fieldItem{"CC Expires", id.CreditCard.Expire},
		fieldItem{"CC CVV", id.CreditCard.SecurityCode},
	}
	
	l := list.New(items, list.NewDefaultDelegate(), width, height)
	l.Title = "Persona Details: " + id.Name
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)

	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "copy value")),
			key.NewBinding(key.WithKeys("esc", "q"), key.WithHelp("esc", "back")),
		}
	}
	l.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "copy selected value to clipboard")),
			key.NewBinding(key.WithKeys("esc", "q"), key.WithHelp("esc", "back to list")),
		}
	}
	return l
}

type model struct {
	state          state
	list           list.Model
	fieldList      list.Model
	textInput      textinput.Model
	vaultKey       []byte
	identities     map[string]Identity
	activeID       string
	tempPassword   string
	err            error
	message        string
	windowWidth    int
	windowHeight   int
}

func initialModel() model {
	ti := textinput.New()
	ti.Focus()

	l := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	l.DisableQuitKeybindings()
	l.Title = "Persona Vault"

	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new")),
			key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "del")),
			key.NewBinding(key.WithKeys("v", "enter"), key.WithHelp("enter", "view")),
			key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "lock")),
			key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		}
	}
	l.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "generate new persona")),
			key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete persona")),
			key.NewBinding(key.WithKeys("v", "enter"), key.WithHelp("enter", "view persona")),
			key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "lock vault")),
			key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit application")),
		}
	}

	m := model{
		textInput: ti,
		list:      l,
	}

	if !vaultExists() {
		m.state = stateInit
		m.textInput.Placeholder = "Set Master Password"
		m.textInput.EchoMode = textinput.EchoPassword
	} else {
		m.state = stateAuth
		m.textInput.Placeholder = "Enter Master Password"
		m.textInput.EchoMode = textinput.EchoPassword
	}

	return m
}

func (m *model) loadIdentitiesList() {
	if m.identities == nil {
		m.list.SetItems(nil)
		return
	}

	var items []list.Item
	for _, id := range m.identities {
		items = append(items, item{
			id:       id.ID,
			name:     id.Name,
			username: id.Username,
		})
	}

	// Sort by name
	sort.Slice(items, func(i, j int) bool {
		return items[i].(item).name < items[j].(item).name
	})

	m.list.SetItems(items)
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth, m.windowHeight = msg.Width, msg.Height
		h, v := lipgloss.NewStyle().Margin(1, 2).GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
		if m.fieldList.Title != "" {
			m.fieldList.SetSize(msg.Width-h, msg.Height-v)
		}
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.err != nil {
			if msg.String() == "enter" || msg.String() == "esc" {
				m.err = nil
			}
			return m, nil
		}
	}

	switch m.state {
	case stateInit:
		m.textInput, cmd = m.textInput.Update(msg)
		cmds = append(cmds, cmd)
		if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "enter" {
			m.tempPassword = m.textInput.Value()
			if m.tempPassword != "" {
				m.state = stateInitConfirm
				m.textInput.Reset()
				m.textInput.Placeholder = "Confirm Master Password"
			}
		}

	case stateInitConfirm:
		m.textInput, cmd = m.textInput.Update(msg)
		cmds = append(cmds, cmd)
		if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "enter" {
			if m.textInput.Value() == m.tempPassword {
				if err := initVault(m.tempPassword); err != nil {
					m.err = err
				} else {
					key, _, err := loadVaultKey(m.tempPassword)
					if err != nil {
						m.err = err
					} else {
						m.vaultKey = key
						m.identities, _ = loadVaultData(m.vaultKey)
						m.loadIdentitiesList()
						m.state = stateList
					}
				}
				m.tempPassword = ""
				m.textInput.Reset()
			} else {
				m.err = fmt.Errorf("passwords do not match")
				m.state = stateInit
				m.textInput.Reset()
				m.textInput.Placeholder = "Set Master Password"
			}
		} else if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "esc" {
			m.state = stateInit
			m.textInput.Reset()
			m.textInput.Placeholder = "Set Master Password"
		}

	case stateAuth:
		m.textInput, cmd = m.textInput.Update(msg)
		cmds = append(cmds, cmd)
		if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "enter" {
			password := m.textInput.Value()
			key, valid, err := loadVaultKey(password)
			if err != nil {
				m.err = err
			} else if !valid {
				m.err = fmt.Errorf("invalid master password")
				m.textInput.Reset()
			} else {
				m.vaultKey = key
				data, err := loadVaultData(key)
				if err != nil {
					m.err = err
				} else {
					m.identities = data
					m.loadIdentitiesList()
					m.state = stateList
				}
			}
		}

	case stateList:
		m.list, cmd = m.list.Update(msg)
		cmds = append(cmds, cmd)
		if keyMsg, ok := msg.(tea.KeyMsg); ok && m.list.FilterState() != list.Filtering {
			switch keyMsg.String() {
			case "q":
				return m, tea.Quit
			case "esc":
				// Lock vault
				for i := range m.vaultKey {
					m.vaultKey[i] = 0
				}
				m.vaultKey = nil
				m.identities = nil
				m.state = stateAuth
				m.textInput.Reset()
				m.textInput.Placeholder = "Enter Master Password"
			case "n":
				// Generate new persona
				newId := generateIdentity()
				if m.identities == nil {
					m.identities = make(map[string]Identity)
				}
				m.identities[newId.ID] = newId
				if err := saveVaultData(m.identities, m.vaultKey); err != nil {
					m.err = err
				} else {
					m.loadIdentitiesList()
				}
			case "d":
				if selected := m.list.SelectedItem(); selected != nil {
					m.activeID = selected.(item).id
					m.state = stateDeleteConfirm
				}
			case "enter", "v":
				if selected := m.list.SelectedItem(); selected != nil {
					m.activeID = selected.(item).id
					idData := m.identities[m.activeID]
					h, v := lipgloss.NewStyle().Margin(1, 2).GetFrameSize()
					m.fieldList = createFieldList(idData, m.windowWidth-h, m.windowHeight-v)
					m.state = stateView
				}
			}
		}

	case stateView:
		m.fieldList, cmd = m.fieldList.Update(msg)
		cmds = append(cmds, cmd)
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			if keyMsg.String() == "esc" || keyMsg.String() == "q" {
				m.activeID = ""
				m.message = ""
				m.state = stateList
			} else if keyMsg.String() == "c" {
				if selected := m.fieldList.SelectedItem(); selected != nil {
					val := selected.(fieldItem).value
					if err := clipboard.WriteAll(val); err != nil {
						m.err = err
					} else {
						m.message = fmt.Sprintf("Copied '%s' to clipboard!", selected.(fieldItem).label)
					}
				}
			} else {
				m.message = "" // clear message on other keys
			}
		}

	case stateDeleteConfirm:
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			if keyMsg.String() == "y" || keyMsg.String() == "enter" {
				delete(m.identities, m.activeID)
				if err := saveVaultData(m.identities, m.vaultKey); err != nil {
					m.err = err
				}
				m.activeID = ""
				m.loadIdentitiesList()
				m.state = stateList
			} else if keyMsg.String() == "n" || keyMsg.String() == "esc" {
				m.activeID = ""
				m.state = stateList
			}
		}
	}

	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	if m.err != nil {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render(fmt.Sprintf("Error: %v\n\nPress enter to continue.", m.err))
	}

	switch m.state {
	case stateInit:
		return fmt.Sprintf("Welcome to Persona Vault TUI\n\n%s\n\n(Press Enter to confirm)", m.textInput.View())
	case stateInitConfirm:
		return fmt.Sprintf("Welcome to Persona Vault TUI\n\n%s\n\n(Press Enter to confirm)", m.textInput.View())
	case stateAuth:
		return fmt.Sprintf("Persona Vault TUI - Locked\n\n%s\n\n(Press Enter to unlock, Ctrl+C to quit)", m.textInput.View())
	case stateList:
		return lipgloss.NewStyle().Margin(1, 2).Render(m.list.View())
	case stateView:
		view := lipgloss.NewStyle().Margin(1, 2).Render(m.fieldList.View())
		if m.message != "" {
			view += "\n  " + lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render(m.message)
		}
		return view
	case stateDeleteConfirm:
		name := ""
		if id, ok := m.identities[m.activeID]; ok {
			name = id.Name
		}
		return fmt.Sprintf("Are you sure you want to permanently delete persona '%s'?\n\n(Press y/Enter to confirm, n/Esc to cancel)", name)
	}

	return ""
}
