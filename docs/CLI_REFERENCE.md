# GitVerse CLI Reference

## Synopsis
`gitverse [flags] [username]`

`gitverse completion <bash|zsh|fish|powershell>`

## Flags
* `--badge <slug>`: Filter the report to a single achievement badge (with unlock date and milestone history).
* `--all`: Print the complete catalog including retired and internal badges.
* `--json`: Output raw structured JSON for automated pipelines.
* `--markdown`: Output the report as a Markdown table.
* `--no-color`: Output plain text without colors (also honours the `NO_COLOR` environment variable).
* `--quiet` (`-q`): Omit the one-time star request footer from text output.
* `--version`: Print the version.
* `--help`: Display help documentation.

## Shell completion

`gitverse completion <shell>` prints a completion script to stdout covering the flags, the `completion` subcommand and the shell names; an unsupported shell exits with status 1 and an error on stderr.

### Bash

```bash
# Current session
source <(gitverse completion bash)

# Persist
echo 'source <(gitverse completion bash)' >> ~/.bashrc
```

### Zsh

Create a user-writable completions directory, add it to `fpath` before `compinit` in `~/.zshrc`, write `_gitverse`, and restart your shell:

```zsh
mkdir -p ~/.zsh/completions
gitverse completion zsh > ~/.zsh/completions/_gitverse
```

Add the following to `~/.zshrc`:

```zsh
fpath=(~/.zsh/completions $fpath)
autoload -Uz compinit && compinit
```

Alternatively, add this to `~/.zshrc` after `compinit`:

```zsh
source <(gitverse completion zsh)
```

### Fish

```fish
mkdir -p ~/.config/fish/completions
gitverse completion fish > ~/.config/fish/completions/gitverse.fish
```

### PowerShell

```powershell
# Current session
gitverse completion powershell | Out-String | Invoke-Expression

# Persist (create the profile directory if it does not exist yet)
$profileDir = Split-Path -Parent $PROFILE
if (-not (Test-Path $profileDir)) { New-Item -ItemType Directory -Force -Path $profileDir | Out-Null }
Add-Content $PROFILE 'gitverse completion powershell | Out-String | Invoke-Expression'
```
