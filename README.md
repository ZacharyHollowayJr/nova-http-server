# Nova

Nova is a minimal Linux-style CLI application and HTTP server written in Go.

## Requirements

- Go 1.23 or newer

## Run interactively

```bash
go run ./cmd/nova
```

## Build executable

Linux/macOS:

```bash
go build -o nova ./cmd/nova
./nova
```

Windows PowerShell:

```powershell
go build -o nova.exe ./cmd/nova
.\nova.exe
```

## Start HTTP server directly

```bash
go run ./cmd/nova serve
```

Change the listening address/port:

```bash
go run ./cmd/nova serve -addr :8080
```

## HTTP endpoints

- `GET /` — Nova homepage
- `GET /api/status` — server status JSON
- `GET /api/health` — health check JSON

## Interactive CLI commands

- `start` — start HTTP server on port 3000
- `start :8080` — start HTTP server on port 8080
- `stop` — gracefully stop HTTP server
- `status` — show server status
- `help` — show commands
- `version` — show version
- `exit` — shut down and exit

Nova uses only the Go standard library; no third-party dependencies are required.
