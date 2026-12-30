# Windows Installation Guide (Go, Pre-built Binary & PowerShell)

This guide walks Windows 10 and Windows 11 users through installing the GitVerse CLI, adding it to `PATH`, and running it from PowerShell or Windows Terminal. GitVerse does not ship an official Winget or Scoop manifest today; use one of the two options below.

---

## 1. Prerequisites

- **Windows 10 or Windows 11**
- **PowerShell 7+** or the built-in **Windows PowerShell 5.1**
- **Windows Terminal** (recommended for Unicode, emoji and color output)
- One of:
  - **Go 1.27 or newer** for Option A (the version in `go.mod`; check with `go version`), or
  - A downloaded **release binary** for Option B
- **GitHub CLI (`gh`)** is optional but helpful: with no username argument, `gitverse` reads the account signed in to `gh auth login`.

Open a new **PowerShell** tab in Windows Terminal for the commands below.

---

## 2. Installation Options

### Option A: Install with the Go toolchain

```powershell
go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest
```

Go places the binary in `%USERPROFILE%\go\bin\gitverse.exe` by default (`$env:GOBIN` or `$env:GOPATH\bin` if you changed them).

If you are building from a clone instead:

```powershell
git clone https://github.com/TheVicky1/GitVerse.git
cd GitVerse
go build -o gitverse.exe ./cmd/gitverse
```

### Option B: Download a pre-built Windows binary

1. Open the [GitVerse Releases](https://github.com/TheVicky1/GitVerse/releases/latest) page.
2. Download the asset for your CPU:
   - `gitverse_<tag>_windows_amd64.exe` for most Intel/AMD PCs
   - `gitverse_<tag>_windows_arm64.exe` for Windows on Arm
   - `SHA256SUMS.txt` to verify the download
3. Extract or move the file to `C:\Tools\gitverse` and rename it to `gitverse.exe` (for example `C:\Tools\gitverse\gitverse.exe`).
4. Optional integrity check and unblock in PowerShell:

```powershell
Get-FileHash C:\Tools\gitverse\gitverse.exe -Algorithm SHA256
Unblock-File C:\Tools\gitverse\gitverse.exe
```

Compare the hash with the matching line in `SHA256SUMS.txt` from the same release.

---

## 3. Configure the Windows `PATH`

### Add the Go bin folder (Option A)

The Go installer normally adds `%USERPROFILE%\go\bin` automatically. To add it for the current user yourself:

```powershell
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
$goBin = Join-Path $env:USERPROFILE "go\bin"
if (($userPath -split ";") -notcontains $goBin) {
  [Environment]::SetEnvironmentVariable("Path", "$userPath;$goBin", "User")
}
```

### Add a custom folder (Option B)

```powershell
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
$toolDir = "C:\Tools\gitverse"
if (($userPath -split ";") -notcontains $toolDir) {
  [Environment]::SetEnvironmentVariable("Path", "$userPath;$toolDir", "User")
}
```

Close and reopen Windows Terminal so the new `PATH` is loaded. Avoid `setx PATH ...` in a way that overwrites the machine `PATH`; the `[Environment]::SetEnvironmentVariable` calls above only append the folder when it is missing.

### Verify the install

```powershell
where.exe gitverse
gitverse --help
gitverse --version
```

`where.exe` should print the full path (for example `C:\Users\<you>\go\bin\gitverse.exe`), and `gitverse --help` should list the flags `--badge`, `--all`, `--json`, `--markdown`, `--no-color` and `--version`.

### Run it

```powershell
# Check the account signed in to GitHub CLI
gh auth login
gitverse

# Check any public profile
gitverse torvalds

# Export JSON for a portfolio or script
gitverse torvalds --json > achievements.json

# Show one badge
gitverse --badge pull-shark torvalds
```

When `gh` is not installed, pass a username explicitly. To raise GitHub rate limits without signing in, set a token for the current session:

```powershell
$env:GH_TOKEN = "ghp_your_token_here"
```

---

## 4. PowerShell Tips & Troubleshooting

### Execution policy errors

If PowerShell blocks a local script such as `scripts\verify-all.ps1`, allow signed local scripts for your user:

```powershell
Set-ExecutionPolicy -Scope CurrentUser -ExecutionPolicy RemoteSigned
```

This is not needed to run `gitverse.exe` itself, only `.ps1` helper scripts.

### Microsoft Defender SmartScreen

Unsigned binaries downloaded from the internet can show "Windows protected your PC". Choose **More info → Run anyway**, or remove the mark of the web before first run:

```powershell
Unblock-File C:\Tools\gitverse\gitverse.exe
```

### UTF-8 output for badge icons and emoji

If medal icons look garbled, switch the console to UTF-8 for the current session:

```powershell
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8
chcp 65001
```

Windows Terminal with PowerShell 7+ usually prints emoji correctly without extra settings. In `cmd.exe`, run `chcp 65001` first.

### "gitverse is not recognized"

1. Run `where.exe gitverse` in a **new** terminal window.
2. Confirm the folder holding `gitverse.exe` is in your user `PATH`:
   ```powershell
   [Environment]::GetEnvironmentVariable("Path", "User") -split ";"
   ```
3. If you installed with Go, check `go env GOBIN` and `go env GOPATH` to find where the binary went.

### GitHub API rate limit

Anonymous requests are limited to 60 per hour. Sign in with `gh auth login`, pass `--json` once at build time, or set `$env:GH_TOKEN` as shown above.

---

## 5. More Documentation

- [Windows Development & Contribution Guide](../CONTRIBUTING-WINDOWS.md)
- [CLI Reference](../CLI_REFERENCE.md)
- [Troubleshooting Runbook](../TROUBLESHOOTING.md)
