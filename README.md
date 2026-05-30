# Persona TUI

A secure, minimal, and interactive TUI application for generating and managing OPSEC fake identities locally, built in Go.

## Features

- **Interactive TUI**: Built with Bubble Tea for a snappy, Vim-like navigable terminal interface.
- **Secure Encryption**: Uses `AES-256-GCM` for encrypting your identities at rest, and `Argon2id` for secure key derivation from your master password.
- **Unpredictable Generation**: Uses cryptographically secure random numbers (`crypto/rand`) to seed the identity generator, guaranteeing that generated identities cannot be linked or traced back to a predictable sequence.
- **Rich Personas**: Generates highly detailed profiles including First/Last Names, Usernames, Passwords, SSNs, Credit Cards, Dates of Birth, Addresses, and more.
- **In-Memory Security**: Your master key is explicitly zeroed out of memory the moment you lock the vault.
- **Quick Copy**: Effortlessly copy specific fields (like passwords or emails) directly to your system clipboard by pressing `c` in the UI.

## Installation

### apt (Debian / Ubuntu)

Download the `.deb` package from the [releases page](https://github.com/mohamed-el-bouchir/persona-tui/releases) and install it:

```bash
# For amd64 systems (x86_64)
wget https://github.com/mohamed-el-bouchir/persona-tui/releases/latest/download/persona-tui_linux_amd64.deb
sudo apt install ./persona-tui_linux_amd64.deb
```

### rpm (Fedora / CentOS / RHEL)

Download the `.rpm` package from the releases page and install it:

```bash
wget https://github.com/mohamed-el-bouchir/persona-tui/releases/latest/download/persona-tui_linux_amd64.rpm
sudo rpm -i persona-tui_linux_amd64.rpm
```

### Pre-compiled Binaries (Tarballs / Zips)

Available for Linux, macOS, and Windows on the [Releases](https://github.com/mohamed-el-bouchir/persona-tui/releases) page.

### From Source

```bash
git clone git@github.com:mohamed-el-bouchir/persona-tui.git
cd persona-tui
go build -o persona-tui
sudo mv persona-tui /usr/local/bin/
```

## Usage

Simply run the application in your terminal:

```bash
persona-tui
```

### Shortcuts

* **`n`**: Generate a new persona
* **`d`**: Delete the highlighted persona
* **`Enter` / `v`**: View details of the highlighted persona
* **`j` / `k` (or `Up` / `Down`)**: Navigate lists and fields
* **`c`**: Copy the highlighted field's value to the clipboard (View mode only)
* **`Esc`**: Lock the vault securely / Go back
* **`q` / `Ctrl+C`**: Quit application

## Data Storage

By default, Persona TUI stores its encrypted database (`vault.enc`) and metadata (`.vault_meta`) in the directory from which it is executed. Ensure this directory is kept secure.

## License

MIT License
