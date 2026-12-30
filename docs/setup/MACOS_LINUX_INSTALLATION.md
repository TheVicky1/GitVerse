# Installing GitVerse on macOS and Linux

This guide covers installing, configuring, upgrading and troubleshooting the GitVerse
CLI on macOS and Linux distributions (Debian/Ubuntu, Fedora, Arch and others). The
compiled CLI is optional: the web checker at
[mygitverse.vercel.app/check/](https://mygitverse.vercel.app/check/) needs no install.

## 1. Installation methods

### Method A: Go toolchain (recommended for Go developers)

GitVerse is a Go module (`github.com/TheVicky1/GitVerse`) and installs with one command:

```bash
go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest
```

The Go toolchain must match `go.mod` (see the `go` directive in
`go.mod`; the release and test workflows use `go-version-file: go.mod`). Install Go from
[go.dev/dl](https://go.dev/dl/) or your package manager, then confirm:

```bash
go version
```

The binary is written to `$(go env GOPATH)/bin`, usually `~/go/bin`.

### Method B: Pre-built release binaries

Each release tag `v*` publishes static binaries (`CGO_ENABLED=0`) for:

| OS | Architecture | Asset pattern |
| --- | --- | --- |
| Linux | amd64 / arm64 | `gitverse_<tag>_linux_<arch>` |
| macOS (darwin) | amd64 / arm64 | `gitverse_<tag>_darwin_<arch>` |

The release also includes `SHA256SUMS.txt`. Download from the repository's GitHub
Releases page (`https://github.com/TheVicky1/GitVerse/releases`). Example for macOS on
Apple Silicon (replace `TAG` with the release tag, for example `v1.3.2`):

```bash
TAG=v1.3.2
ARCH=arm64   # use amd64 on Intel Macs; on Linux use linux-amd64 or linux-arm64
curl -L -o gitverse "https://github.com/TheVicky1/GitVerse/releases/download/${TAG}/gitverse_${TAG}_darwin_${ARCH}"
chmod +x gitverse
sudo mv gitverse /usr/local/bin/gitverse
```

Verify the checksum before running a downloaded binary:

```bash
curl -L -o SHA256SUMS.txt "https://github.com/TheVicky1/GitVerse/releases/download/${TAG}/SHA256SUMS.txt"
shasum -a 256 gitverse        # Linux: sha256sum gitverse
grep "gitverse_${TAG}_darwin_${ARCH}" SHA256SUMS.txt
```

### Method C: Homebrew

GitVerse does **not** publish an official Homebrew tap or formula. Homebrew users on
macOS or Linuxbrew should use Method A (`go install`) or Method B (pre-built binary).
If you maintain a personal tap that packages the release binaries, treat it as
unsupported and update it yourself when new tags are published.

## 2. Environment and PATH configuration

If `go install` placed the binary in `~/go/bin`, add that directory to your PATH.

Bash (`~/.bashrc` or `~/.bash_profile` on macOS):

```bash
export PATH="$HOME/go/bin:$PATH"
```

Zsh (`~/.zshrc`):

```zsh
export PATH="$HOME/go/bin:$PATH"
```

Fish (`~/.config/fish/config.fish`):

```fish
fish_add_path $HOME/go/bin
```

Reload your shell, then verify:

```bash
gitverse --version   # prints: gitverse <version>
which gitverse       # or: command -v gitverse
```

## 3. Shell completions and aliases

GitVerse supports completions for bash, zsh, fish and PowerShell:

```bash
# Bash
gitverse completion bash > /etc/bash_completion.d/gitverse   # or source it from ~/.bashrc

# Zsh (make sure the directory is in fpath and compinit is loaded)
mkdir -p ~/.zsh/completions
gitverse completion zsh > ~/.zsh/completions/_gitverse

# Fish
gitverse completion fish > ~/.config/fish/completions/gitverse.fish
```

A short alias is convenient:

```bash
alias gv="gitverse"        # add to ~/.bashrc or ~/.zshrc
alias gv="gitverse"        # fish: add to ~/.config/fish/config.fish and run `funcsave gv`
```

Run `gitverse` with no arguments to check your own profile, or `gitverse <username>`
for any public profile. For private repository awareness, log in with GitHub CLI once
(`gh auth login`); GitVerse reuses the existing `gh` session.

## 4. Upgrading GitVerse

With the Go toolchain:

```bash
go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest
gitverse --version
```

With a pre-built binary, download the new tag's asset as in Method B and replace the
binary in `/usr/local/bin`. With your own Go build from a clone:

```bash
git pull
go build -o gitverse ./cmd/gitverse
```

## 5. Troubleshooting

- **Permission denied when running the binary:**
  `chmod +x gitverse` (and `chmod +x ~/go/bin/gitverse` if installed via Go).
- **macOS Gatekeeper blocks an unsigned downloaded binary** ("cannot be opened because
  the developer cannot be verified"):
  ```bash
  xattr -d com.apple.quarantine /usr/local/bin/gitverse
  ```
  Only do this for binaries you downloaded from the official GitVerse releases page
  and verified against `SHA256SUMS.txt`.
- **`command not found`:** confirm `$(go env GOPATH)/bin` (usually `~/go/bin`) or
  `/usr/local/bin` is in `PATH` and reload your shell.
- **Wrong architecture / "exec format error":** download the asset matching
  `uname -s` (Darwin/Linux) and `uname -m` (x86_64 → amd64, arm64/aarch64 → arm64).
- **Go install fails with a Go version error:** update Go to the version required by
  `go.mod`.
- **Private repositories are not detected:** run `gh auth login` and check
  `gh auth status`; the web checker also offers optional GitHub sign-in with an
  ephemeral, immediately revoked token.
- **Rate limits:** unauthenticated GitHub API limits are low; authenticated `gh` or web
  sign-in raises them. See `docs/RATE_LIMITS.md`.
