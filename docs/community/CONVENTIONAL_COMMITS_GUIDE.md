# Conventional Commits Cheatsheet

New to GitVerse, or to open source in general? This short guide is for you. GitVerse uses
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) so that anyone can read the Git history and
understand what changed without opening every diff.

## Why it matters

- **Clear history:** a commit subject says what kind of change it is and which part of the project it touches.
- **Easier reviews:** maintainers can see at a glance that a docs PR only changes docs.
- **Predictable release notes:** changes can be grouped by type when release notes are written.

## Message format

```text
<type>(<optional scope>): <short description in lowercase>
```

Keep the subject short, use the imperative mood ("add", not "added"), and do not end it with a full stop.

GitVerse-flavoured examples:

```text
docs(guides): add Starstruck achievement playbook
fix(webui): resolve mobile nav focus trap
feat(catalog): add new GitHub badge metadata
test(counters): add edge case for forked repos
```

## Common types

| Type | Use for |
|---|---|
| `docs` | Documentation only |
| `feat` | A new feature or capability |
| `fix` | A bug fix |
| `style` | Formatting or whitespace, with no behaviour change |
| `refactor` | Code restructuring with no behaviour change |
| `perf` | A performance improvement |
| `test` | Adding or updating tests |
| `ci` | CI/CD workflow changes |
| `chore` | Maintenance and dependency bumps |

A scope is optional but helpful: `catalog`, `webui`, `counters`, `guides` and `docs` are common in this repository.
For a breaking change, add a footer such as `BREAKING CHANGE: the --json flag now omits private fields`.

## Fixing a mistyped commit

Before you push, amend the commit:

```powershell
git commit --amend -m "docs(guides): add Starstruck achievement playbook"
```

After pushing, add a new commit instead of rewriting shared history.

## Learn more

- [Git Workflow and commit guidelines](../GIT_WORKFLOW.md)
- [Contributing to GitVerse](../../CONTRIBUTING.md)
- [Beginner contributing guide](../CONTRIBUTING-BEGINNERS.md)
