package cli

import (
	"fmt"
	"io"
	"strings"
)

// completionFlags is the single source of truth for the flags the scripts complete.
var completionFlags = []string{"--badge", "--all", "--json", "--markdown", "--no-color", "--quiet", "--version", "--help"}

// completionShells lists the shells Completion can generate a script for.
var completionShells = []string{"bash", "zsh", "fish", "powershell"}

var flagDescriptions = map[string]string{
	"--badge":    "show one catalog badge",
	"--all":      "also list the archive, every highlight and each badge's notes",
	"--json":     "print the report as JSON",
	"--markdown": "print the report as a Markdown table",
	"--no-color": "plain text output",
	"--quiet":    "omit the star request footer in text output (-q)",
	"--version":  "print the version",
	"--help":     "show help",
}

const completionDescription = "print a shell completion script"

// Completion writes the completion script for shell to w.
func Completion(w io.Writer, shell string) error {
	var script string
	switch shell {
	case "bash":
		script = bashScript()
	case "zsh":
		script = zshScript()
	case "fish":
		script = fishScript()
	case "powershell":
		script = powershellScript()
	default:
		return fmt.Errorf("unsupported shell %q (supported: %s)", shell, strings.Join(completionShells, ", "))
	}
	_, err := io.WriteString(w, script)
	return err
}

func bashScript() string {
	return strings.NewReplacer(
		"{{FLAGS}}", strings.Join(completionFlags, " "),
		"{{SHELLS}}", strings.Join(completionShells, " "),
	).Replace(`# source <(gitverse completion bash)
_gitverse() {
    local cur prev
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    COMPREPLY=()
    if [ "$COMP_CWORD" -eq 2 ] && [ "$prev" = "completion" ]; then
        COMPREPLY=( $(compgen -W "{{SHELLS}}" -- "$cur") )
        return 0
    fi
    case "$cur" in
        -*)
            COMPREPLY=( $(compgen -W "{{FLAGS}}" -- "$cur") )
            return 0
            ;;
    esac
    if [ "$COMP_CWORD" -eq 1 ]; then
        COMPREPLY=( $(compgen -W "completion {{FLAGS}}" -- "$cur") )
    fi
    return 0
}
complete -F _gitverse gitverse
`)
}

func zshScript() string {
	var flags strings.Builder
	for _, f := range completionFlags {
		fmt.Fprintf(&flags, "    '%s:%s'\n", f, strings.ReplaceAll(flagDescriptions[f], "'", `'\''`))
	}
	return strings.NewReplacer(
		"{{FLAGS}}", strings.TrimRight(flags.String(), "\n"),
		"{{SHELLS}}", strings.Join(completionShells, " "),
		"{{DESC}}", completionDescription,
	).Replace(`#compdef gitverse
# gitverse completion zsh > "${fpath[1]}/_gitverse"
_gitverse() {
  local -a flags
  flags=(
{{FLAGS}}
  )
  if (( CURRENT == 3 )) && [[ ${words[2]} == completion ]]; then
    compadd -- {{SHELLS}}
    return
  fi
  if [[ $PREFIX == -* ]]; then
    _describe -t flags 'flag' flags
    return
  fi
  if (( CURRENT == 2 )); then
    local -a subcommands
    subcommands=('completion:{{DESC}}')
    _describe -t commands 'command' subcommands
  fi
}
if [[ ${funcstack[1]} == _gitverse ]]; then
  _gitverse "$@"
else
  compdef _gitverse gitverse
fi
`)
}

func fishScript() string {
	var flags strings.Builder
	for _, f := range completionFlags {
		fmt.Fprintf(&flags, "complete -c gitverse -l %s -d '%s'\n", strings.TrimPrefix(f, "--"), strings.ReplaceAll(flagDescriptions[f], "'", `\'`))
	}
	return strings.NewReplacer(
		"{{FLAGS}}", flags.String(),
		"{{SHELLS}}", strings.Join(completionShells, " "),
		"{{DESC}}", completionDescription,
	).Replace(`# gitverse completion fish > ~/.config/fish/completions/gitverse.fish
complete -c gitverse -f
{{FLAGS}}complete -c gitverse -f -n '__fish_use_subcommand' -a completion -d '{{DESC}}'
complete -c gitverse -f -n '__fish_seen_subcommand_from completion; and not __fish_seen_subcommand_from {{SHELLS}}' -a '{{SHELLS}}'
`)
}

func powershellScript() string {
	var flags strings.Builder
	for _, f := range completionFlags {
		fmt.Fprintf(&flags, "        '%s' = '%s'\n", f, strings.ReplaceAll(flagDescriptions[f], "'", "''"))
	}
	shells := "'" + strings.Join(completionShells, "', '") + "'"
	return strings.NewReplacer(
		"{{FLAGS}}", strings.TrimRight(flags.String(), "\n"),
		"{{SHELLS}}", shells,
		"{{DESC}}", completionDescription,
	).Replace(`# gitverse completion powershell | Out-String | Invoke-Expression
Register-ArgumentCompleter -Native -CommandName gitverse,gitverse.exe -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $words = @($commandAst.CommandElements | ForEach-Object { $_.ToString() })
    $done = $words.Count
    if ($wordToComplete -ne '') { $done = $done - 1 }
    $flags = [ordered]@{
{{FLAGS}}
    }
    $candidates = [ordered]@{}
    if ($done -eq 2 -and $words[1] -eq 'completion') {
        foreach ($s in @({{SHELLS}})) { $candidates[$s] = "$s shell" }
    } elseif ($done -eq 1) {
        $candidates['completion'] = '{{DESC}}'
        foreach ($f in $flags.Keys) { $candidates[$f] = $flags[$f] }
    } elseif ($wordToComplete -like '-*') {
        foreach ($f in $flags.Keys) { $candidates[$f] = $flags[$f] }
    }
    foreach ($name in $candidates.Keys) {
        if ($name -like "$wordToComplete*") {
            [System.Management.Automation.CompletionResult]::new($name, $name, 'ParameterValue', $candidates[$name])
        }
    }
}
`)
}
