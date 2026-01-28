# Client-Server Go App + Cisco Packet Tracer (Variant 9)

## Structure
- `cmd/server/main.go` — HTTP server (GET/POST/DELETE) on `http://localhost:8080/`
- `cmd/client/main.go` — client (sends POST requests)
- `data/network_logs.json` — generated log file (JSON)

## Run server
```powershell
go run .\cmd\server
