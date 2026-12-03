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

Release the two modules in this order:

1. Release `cmdmanlib` with `just release cmdmanlib --release`. It is tagged `cmdmanlib/vX.Y.Z`.
2. In `cmdmancli`, require that tag with `go get github.com/ngicks/cmdman/cmdmanlib@vX.Y.Z` and `go mod tidy`, then commit the change.
3. Release `cmdmancli` with `just release cmdmancli --release`.

Between releases, `cmdmancli` requires `cmdmanlib` by the pseudo-version of a pushed commit.

## Architecture

### Basic

![](/image/architecture.webp)
