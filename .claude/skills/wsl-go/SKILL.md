---
name: wsl-go
description: Run Go, task, tests, lint or builds for Gleipnet. Use before any go or task command in this repo — Windows Smart App Control blocks Go test binaries, so everything runs in WSL Debian through scripts/wsl.sh. Also use when a test "hangs", exits with no output, or a Windows go command is not found.
---

# Running Go for Gleipnet

Windows Smart App Control blocks unsigned executables: every `*.test.exe`,
`covdata.exe`, and the built `Gleipnet.exe`. Go is also not on the Windows
PATH. So every Go command runs in WSL Debian (ADR-0008). Never turn Smart App
Control off; it is a security control.

## The one command shape

From the repo root in Git Bash on Windows:

```sh
MSYS_NO_PATHCONV=1 wsl -d Debian --cd "$(pwd -W)" -- bash scripts/wsl.sh '<command>'
```

`<command>` runs at the repo root with Go 1.27 from `~/sdk/go`. Examples:

| Want | `<command>` |
| --- | --- |
| Full gate | `go tool -modfile=tools/go.mod task ci` |
| Unit tests | `go tool -modfile=tools/go.mod task test` |
| One package | `go test -count=1 ./validate -run TestRules` |
| Nested module (vendor, `cmd/gleip`) | `cd plugins/frr && go test -count=1 ./...` |
| Race | `go tool -modfile=tools/go.mod task test:race` |
| Regenerate goldens | `go tool -modfile=tools/go.mod task fixtures:update` |
| Coverage per file | `go tool -modfile=tools/go.mod task cover:check` |
| List tasks | `go tool -modfile=tools/go.mod task --list` |

## Traps

- **`MSYS_NO_PATHCONV=1` is required.** Without it Git Bash rewrites `/mnt/c/...` into a Windows path.
- **No inline `$var` or loops in `<command>`.** Quoting through Git Bash, wsl and
  bash mangles them. Write a script file into the repo or scratchpad and run
  `bash path/to/script.sh` instead.
- **`file` and `ldd` are not installed** in WSL Debian; `build:check-static` uses
  `go version -m` instead.
- **Git hooks** run `task` and fail on a Windows commit. Commit from WSL
  (`wsl -d Debian --cd "$(pwd -W)" -- git commit ...`), and only when the owner asked.
- **Long runs** (`task ci` takes minutes; fuzz is 30 s per target): run in the
  background and wait for the completion notice. Read the log when it ends.

## Setup (already done 2026-12-19)

Go 1.27.5 Linux tarball in `~/sdk/go` (checksum verified), `gcc` from apt for
`-race`. Undo: `wsl -d Debian rm -rf ~/sdk ~/go` and
`wsl -d Debian -u root -- apt-get remove -y gcc`.
