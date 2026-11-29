# Installing GitVerse CLI on Windows

This walkthrough covers Windows 10 and 11 in PowerShell or Windows Terminal. It complements the
[Windows development guide](../CONTRIBUTING-WINDOWS.md), which focuses on building the project from source.

## Prerequisites

- Windows 10 or 11.
- Windows PowerShell 5.1 or PowerShell 7+. [Windows Terminal](https://aka.ms/terminal) is recommended for Unicode
  badge icons and colour output.
- For Option A, the Go toolchain (1.25 or newer, as listed in the [README](../../README.md)).

## Option A: install with the Go toolchain

```powershell
go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest
```

`go install` places the executable in `%USERPROFILE%\go\bin`. Add that folder to your **user** `Path` so the command
is available in new terminals:

```powershell
$goBin = Join-Path $env:USERPROFILE "go\bin"
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$goBin*") {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$goBin", "User")
}
$env:Path += ";$goBin"
```

## Option B: use a pre-built Windows binary

1. Download the latest Windows `.exe` archive from the repository's
   [GitHub Releases](https://github.com/TheVicky1/GitVerse/releases).
2. Extract it to `C:\Tools\gitverse` and add that folder to your user `Path`:

```powershell
$toolDir = "C:\Tools\gitverse"
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$toolDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$toolDir", "User")
}
$env:Path += ";$toolDir"
```

Close and reopen the terminal after changing the persistent `Path`.

## Verify the installation

```powershell
where.exe gitverse
gitverse --help
```

## PowerShell tips and troubleshooting

- **Command not found:** reopen the terminal, then rerun `where.exe gitverse`; the persistent user `Path` is read only
  when a new process starts.
- **SmartScreen or unsigned-binary warning:** check that the archive came from the project's Releases page, then use
  "More info" → "Run anyway" only for a binary you trust. Building from source with `go install` avoids this prompt.
- **Execution policy blocks a local script:** for scripts you trust, set
  `Set-ExecutionPolicy -Scope CurrentUser -ExecutionPolicy RemoteSigned` (see the
  [Windows development guide](../CONTRIBUTING-WINDOWS.md)).
- **Garbled badge icons or emojis:** switch the console to UTF-8:

```powershell
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
chcp 65001
```

## Related documentation

- [CLI reference](../CLI_REFERENCE.md)
- [Troubleshooting authentication](../TROUBLESHOOTING_AUTH.md)
- [Windows development and contribution guide](../CONTRIBUTING-WINDOWS.md)
