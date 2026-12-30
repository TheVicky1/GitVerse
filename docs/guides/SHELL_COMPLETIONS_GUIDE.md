# Shell Completions Guide

GitVerse can print a completion script for Bash, Zsh, Fish, and PowerShell with the `gitverse completion` subcommand. The generated script completes the `completion` subcommand itself, its shell names, and every GitVerse flag.

---

## 1. Synopsis and Supported Shells

```text
gitverse completion <bash|zsh|fish|powershell>
```

- Supported shells: `bash`, `zsh`, `fish`, `powershell`.
- `gitverse completion --help` (or `-h`) prints the CLI usage and exits successfully.
- `gitverse completion` with no shell, an unsupported shell (for example `tcsh`), or more than one shell exits with an error on stderr and prints no script.

The script always writes to stdout, so redirect it to a file or source it directly.

---

## 2. What Gets Completed

`internal/cli/completion.go` is the single source of truth. The generated scripts complete:

| Item | Values |
| :--- | :--- |
| Subcommands | `completion` |
| Completion shells | `bash`, `zsh`, `fish`, `powershell` |
| Flags | `--badge`, `--all`, `--json`, `--markdown`, `--no-color`, `--version`, `--help` |

Each flag carries a short description in the completion menu (for example `--markdown` prints the report as a Markdown table, `--no-color` prints plain text).

---

## 3. Installing Completions

### Bash

Current session:

```bash
source <(gitverse completion bash)
```

Persist for future sessions:

```bash
echo 'source <(gitverse completion bash)' >> ~/.bashrc
source ~/.bashrc
```

Alternatively, save the script and source it from your profile:

```bash
mkdir -p ~/.local/share/bash-completion/completions
gitverse completion bash > ~/.local/share/bash-completion/completions/gitverse
```

The script registers the `_gitverse` function with `complete -F _gitverse gitverse`.

### Zsh

Create a user-writable completions directory, write `_gitverse` into it, and add the directory to `fpath` before `compinit` in `~/.zshrc`:

```zsh
mkdir -p ~/.zsh/completions
gitverse completion zsh > ~/.zsh/completions/_gitverse
```

Then add to `~/.zshrc`:

```zsh
fpath=(~/.zsh/completions $fpath)
autoload -Uz compinit && compinit
```

Or source the script directly after `compinit`:

```zsh
source <(gitverse completion zsh)
```

The generated script starts with `#compdef gitverse`, so it can also be written to any directory already on your `fpath` (for example `${fpath[1]}/_gitverse`). Restart Zsh after installing.

### Fish

```fish
mkdir -p ~/.config/fish/completions
gitverse completion fish > ~/.config/fish/completions/gitverse.fish
```

Fish loads completion files from `~/.config/fish/completions/` automatically. Open a new shell or run `source ~/.config/fish/completions/gitverse.fish` to load it immediately.

### PowerShell

Current session:

```powershell
gitverse completion powershell | Out-String | Invoke-Expression
```

Persist in your PowerShell profile:

```powershell
$profileDir = Split-Path -Parent $PROFILE
if (-not (Test-Path $profileDir)) { New-Item -ItemType Directory -Force -Path $profileDir | Out-Null }
Add-Content $PROFILE 'gitverse completion powershell | Out-String | Invoke-Expression'
```

Then reload the profile, or open a new PowerShell window:

```powershell
. $PROFILE
```

The script registers a native argument completer with `Register-ArgumentCompleter -Native -CommandName gitverse,gitverse.exe`.

---

## 4. Verifying and Running the CLI Tests

From the repository root:

```bash
go test ./internal/cli/...
```

The completion tests in `internal/cli/completion_test.go` cover:

- `TestCompletionScripts`: every supported shell emits a non-empty script with the right completion markers, the `completion` subcommand, every flag in `completionFlags`, and every shell name. It also checks that the test table and `completionShells` stay in sync.
- `TestCompletionFlagsCoverUsage`: every `--flag` mentioned in the CLI usage text is present in `completionFlags`, so a new flag cannot be documented but left out of completions.
- `TestCompletionSyntax`: runs `bash -n`, `zsh -n`, or `fish --no-execute` on the generated script when that shell is on `PATH`.
- `TestCompletionPowerShellSyntax`: parses the generated script with `pwsh` or `powershell` when available.
- `TestCompletionErrors` and `TestRunCompletion`: unsupported or missing shell errors, engine-level `Run` behavior, and `--help`/`-h`.

Shells that are not installed are skipped by the syntax tests, so a partial run on Windows is expected.

### Adding a New Flag

1. Add the flag to `completionFlags` and a description to `flagDescriptions` in `internal/cli/completion.go`.
2. Mention the flag in the CLI `usage` string in `internal/cli/cli.go` and in [CLI Reference](../CLI_REFERENCE.md).
3. Run `go test ./internal/cli/...` to confirm the scripts and flag coverage tests pass.

---

## 5. Troubleshooting

| Symptom | Cause and fix |
| :--- | :--- |
| `unsupported shell "tcsh" (supported: bash, zsh, fish, powershell)` | Use one of the four supported shell names. The error lists the valid values. |
| `completion needs a shell` | Pass a shell: `gitverse completion bash`. |
| Completions work only in the current terminal | You sourced the script but did not persist it. Add the source or redirect line to `~/.bashrc`, `~/.zshrc`, your Fish completions directory, or `$PROFILE`. |
| Zsh shows `_gitverse` not found | Add the directory holding `_gitverse` to `fpath` before `compinit`, or source `completion zsh` after `compinit`, then restart Zsh. |
| PowerShell profile write fails | Create the profile directory first with `New-Item -ItemType Directory -Force -Path (Split-Path -Parent $PROFILE)`. |
| PowerShell blocks the profile script | Check `Get-ExecutionPolicy`; profile scripts may be blocked by your execution policy. |
| `gitverse: command not found` | Build or install the CLI first (`go build -o gitverse ./cmd/gitverse` or `go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest`) and make sure it is on `PATH`. |
| Bash syntax tests are skipped (WSL shim) | The WSL `bash` on the host has no installed distribution, so the syntax check skips with a message. Run the tests on Linux or macOS to exercise Bash syntax checking. |
