# Tea

A tiny Go CLI: project manager, reverse proxy, and tunnel in one. Same workflow locally and on a cloud VPS so you can track and give feedback on apps without push/merge/deploy — just a link.

## Install

```bash
go install github.com/pikachu/tea/cmd/tea@latest
```

Or clone and build:

```bash
go build -o tea ./cmd/tea
```

## Usage

- **Register** (from a project directory):  
  `tea register <name> <command>`  
  Example: `tea register myapp "pnpm dev"`  
  Optional: `--port <n>` to set a preferred port.

- **Run by name** (from anywhere):  
  `tea <name>`  
  Optional: `--port <n>` to prefer a port for this run.

- **Run by current directory**:  
  `tea` with no arguments runs the app registered for the current directory.

- **List** registered apps:  
  `tea list`

- **Remove** an app:  
  `tea remove <name>`

## Config

State is stored in `~/.config/tea/apps.json` (or `$XDG_CONFIG_HOME/tea/apps.json`). Port lock files live under `~/.config/tea/ports/`.

