# Installing GitVerse on macOS and Linux

This guide covers installing the GitVerse command-line tool on macOS and on common Linux distributions, putting it on your `PATH`, and keeping it up to date.

GitVerse is a free, open-source GitHub achievement tracker. The web checker works in a browser at [mygitverse.vercel.app/check/](https://mygitverse.vercel.app/check/); the CLI described here is the programmatic interface. It is not affiliated with GitHub.

## Prerequisites

- Go 1.21 or newer for the `go install` method (check with `go version`).
- The official GitHub CLI `gh` for private-repository-aware checks (optional, but recommended). See the [authentication troubleshooting guide](../TROUBLESHOOTING_AUTH.md). Sign in with `gh auth login --scopes repo`.
- Basic familiarity with your shell's startup files (`~/.zshrc`, `~/.bashrc`, or `~/.config/fish/config.fish`).

## Method A: Go toolchain (recommended)

This is the method shown in the project README and works on both macOS and Linux:

```bash
go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest
```

Verify the result:

```bash
gitverse --version
gitverse <username>
```

## Method B: Pre-built binary from GitHub Releases

If you do not want to install Go, download a release archive for your platform from the [Releases page](https://github.com/TheVicky1/GitVerse/releases), unpack it, and move the binary into a directory on your `PATH`.

For example, with `curl` and `tar` (replace the version and asset name with the one you downloaded):

```bash
mkdir -p ~/.local/bin
curl -fL -o /tmp/gitverse.tar.gz \
  https://github.com/TheVicky1/GitVerse/releases/download/<version>/<asset-for-your-platform>.tar.gz
tar -xzf /tmp/gitverse.tar.gz -C /tmp
install -m 0755 /tmp/gitverse ~/.local/bin/gitverse
```

Or with `wget`:

```bash
wget -O /tmp/gitverse.tar.gz \
  https://github.com/TheVicky1/GitVerse/releases/download/<version>/<asset-for-your-platform>.tar.gz
```

Always download release assets from the official `TheVicky1/GitVerse` repository and prefer the newest release.

## Method C: Homebrew (macOS / Linuxbrew)

There is no official Homebrew tap for GitVerse at the time of writing. If a tap is added in a future release, installation will look like:

```bash
brew install thevicky1/tap/gitverse
```

Until then, use Method A or Method B. Installing the Go toolchain itself is straightforward on macOS:

```bash
brew install go
```

On Linux, use your distribution's package manager, for example `sudo apt install golang-go` on Debian/Ubuntu, `sudo pacman -S go` on Arch, or `sudo dnf install golang` on Fedora.

## Environment and PATH configuration

`go install` places binaries in `~/go/bin`. Add it to your shell's `PATH` so `gitverse` can be found.

Bash (`~/.bashrc` or `~/.bash_profile`):

```bash
export PATH="$HOME/go/bin:$HOME/.local/bin:$PATH"
```

Zsh (`~/.zshrc`), the macOS default:

```bash
export PATH="$HOME/go/bin:$HOME/.local/bin:$PATH"
```

Fish (`~/.config/fish/config.fish`):

```fish
fish_add_path $HOME/go/bin $HOME/.local/bin
```

Reload the shell (`source ~/.zshrc`, `source ~/.bashrc`, or open a new terminal) and confirm:

```bash
which gitverse
gitverse --version
```

## Shell completions and aliases

A short alias is convenient for day-to-day use:

```bash
alias gv="gitverse"
```

If your shell setup provides command completion for Go-installed binaries, enable it following that tool's documentation; there is no separate completion script to install for GitVerse.

## Upgrading

With the Go toolchain, reinstalling the latest version is enough:

```bash
go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest
```

For a release binary, download the new archive and replace the file in `~/.local/bin` using the same `install -m 0755` command as above. Check the [CHANGELOG](../../CHANGELOG.md) before upgrading for any behaviour changes.

## Troubleshooting

- **`gitverse: command not found`** — `~/go/bin` or `~/.local/bin` is not on your `PATH`. Revisit the environment section and open a new terminal.
- **Permission denied when running the binary** — release archives do not always preserve the executable bit. Run `chmod +x ~/.local/bin/gitverse` (or use `install -m 0755` as shown above).
- **macOS says the binary cannot be opened** — macOS Gatekeeper may block binaries downloaded outside the App Store. Allow the specific binary in System Settings → Privacy & Security, or build from source with Method A.
- **`go: cannot find main module`** — `go install <module>@latest` does not need a local module; run it from any directory. A Go version older than 1.21 may need upgrading.
- **Private achievements are missing** — the CLI uses an existing `gh auth login` for private-repository-aware checks. Run `gh auth status` and `gh auth refresh -s repo`, or see the [auth troubleshooting guide](../TROUBLESHOOTING_AUTH.md).
- **No token should be pasted into GitVerse** — the CLI reuses local `gh` credentials; a manually created personal access token is not required.
