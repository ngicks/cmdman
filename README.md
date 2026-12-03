# cmdman

A simple shell command daemonizor written in Go which runs blocking commands in background and let you control them through CLI and TUI.

## TUI

`cmdman tui` opens an interactive terminal UI with two tabs:

- **Commands** — list, inspect, and control supervised commands with a live preview.
- **Compose** — browse compose projects; view a project's definition (`enter`), edit its file (`e`), run compose up (`a`), or cycle the project's mux layout (`c`).

Listing a project's mux layouts and applying one is `cmdman tui widget project-manager`.

Choose the startup tab with `--tab=commands|compose` (default `commands`). Run the TUI inside a tmux popup with `--popup`, sized and positioned via `--popup-width`, `--popup-height`, `--popup-x`, and `--popup-y` (explicit percentages, e.g. `80%`).

## Build

The repository holds two Go modules and no root `go.mod`:

- `cmdmanlib` is the library: the supervision service, compose, the multiplexer layer, the store and the IPC contract.
- `cmdmancli` is the `cmdman` binary: the cobra commands, the CLI presentation and the TUI.

Run tasks with [just](https://just.systems) from the repository root:

```sh
just work   # create the local go.work that joins both modules
just build  # build every module and write the binary to bin/cmdman
just check  # format, lint, vet and test every module
```

`go.work` is not committed, so run `just work` once per checkout before building or testing either module.

## Architecture

### Basic

![](/image/architecture.webp)
