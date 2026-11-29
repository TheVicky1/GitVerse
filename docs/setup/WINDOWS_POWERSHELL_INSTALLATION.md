# Installing GitVerse on Windows (PowerShell & Windows Terminal)

This guide walks Windows 10/11 users through installing the GitVerse CLI, putting it on
`PATH`, and verifying it from PowerShell or Windows Terminal. It covers both the Go
toolchain route and a pre-built `.exe`.

## Prerequisites

- Windows 10 or 11.
- Either [PowerShell 7+](https://aka.ms/powershell) or the built-in Windows PowerShell 5.1.
- [Windows Terminal](https://aka.ms/terminal) (recommended, not required).
- For Option A only: a working [Go toolchain](https://go.dev/dl/) (1.21 or newer).

## Option A — Install with the Go toolchain

From any PowerShell window:

```powershell
go install github.com/TheVicky1/GitVerse/cmd/gitverse@latest
```

Go places the binary in `%USERPROFILE%\go\bin`. Add that folder to your **User**
environment variables so every new shell can find it:

```powershell
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($userPath -notlike "*$env:USERPROFILE\go\bin*") {
    [Environment]::SetEnvironmentVariable('Path', "$userPath;$env:USERPROFILE\go\bin", 'User')
}
```

Open a **new** terminal so the updated `PATH` is loaded, then verify:

```powershell
where.exe gitverse
gitverse --help
```

## Option B — Use a pre-built Windows binary

1. Open the repository's [Releases page](https://github.com/TheVicky1/GitVerse/releases) and
   download the latest Windows `.exe` asset (for example `gitverse_windows_amd64.exe`).
2. Create a tools folder and extract/rename the binary into it:

   ```powershell
   New-Item -ItemType Directory -Path 'C:\Tools\gitverse' -Force | Out-Null
   Move-Item -LiteralPath '.\gitverse_windows_amd64.exe' -Destination 'C:\Tools\gitverse\gitverse.exe'
   ```

3. Add the folder to your User `PATH`:

   ```powershell
   $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
   if ($userPath -notlike '*C:\Tools\gitverse*') {
       [Environment]::SetEnvironmentVariable('Path', "$userPath;C:\Tools\gitverse", 'User')
   }
   ```

4. Open a new terminal and verify with `where.exe gitverse` and `gitverse --help`.

## PowerShell tips

- **UTF-8 output.** GitVerse prints badge icons and emoji. In Windows PowerShell 5.1, set:

  ```powershell
  [Console]::OutputEncoding = [System.Text.Encoding]::UTF8
  ```

  PowerShell 7 already defaults to UTF-8.

- **Execution policy.** Installing or running a helper script may be blocked by the default
  policy. For the current user only:

  ```powershell
  Set-ExecutionPolicy -Scope CurrentUser -ExecutionPolicy RemoteSigned
  ```

- **Defender SmartScreen.** A downloaded unsigned `.exe` may show a warning. Confirm the
  asset comes from the official Releases page before choosing *More info → Run anyway*.

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| `gitverse` is not recognised | The `PATH` change needs a new terminal; re-check with `where.exe gitverse`. |
| `go: command not found` | Install Go and reopen the terminal so its `bin` directory is on `PATH`. |
| Garbled badge icons | Set `[Console]::OutputEncoding` as above, or use Windows Terminal with UTF-8. |
| `ExecutionPolicy` error | Use the per-user `RemoteSigned` setting shown above. |
| SmartScreen blocks the binary | Verify the download source, then use the *More info* link in the warning. |

For general help, see [docs/TROUBLESHOOTING.md](../TROUBLESHOOTING.md) and the
[CLI reference](../CLI_REFERENCE.md).
