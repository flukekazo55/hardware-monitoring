# Check Hardware Windows

Realtime PC hardware monitoring app with:
- Go backend (`backend/`) for hardware collection and WebSocket streaming
- Angular 18 frontend (`frontend/`) dashboard with NgRx state management

## Features

- Hardware info:
  - Hostname, platform, kernel, uptime
  - CPU model and core counts
  - Memory capacity
  - Disk inventory
- Current usage:
  - CPU percentage
  - Memory usage
  - Disk usage per mount
  - Network sent/received bytes
- Current temperature:
  - Sensor temperature values from:
    - gopsutil sensors
    - Windows ACPI/WMI thermal zones
    - Windows performance thermal zones (`Win32_PerfRawData_Counters_ThermalZoneInformation`)
    - LibreHardwareMonitor WMI namespace (`root\LibreHardwareMonitor`)
    - OpenHardwareMonitor WMI namespace (`root\OpenHardwareMonitor`)
- Realtime updates over WebSocket

## Backend

Run from `backend/`:

```bash
go mod tidy
go test ./...
go run ./cmd/server
```

Environment variables:
- `PORT` (default `8080`)
- `CORS_ORIGIN` (default `http://localhost:4200`)
- `STREAM_INTERVAL` (default `2s`)

HTTP endpoints:
- `GET /healthz`
- `GET /api/v1/hardware/info`
- `GET /ws/hardware` (WebSocket stream)

Temperature note for Windows:
- Laptop thermal zones are typically read from ACPI/WMI.
- Desktop CPUs/GPUs are commonly exposed through LibreHardwareMonitor/OpenHardwareMonitor.
- If desktop temperatures are empty, run LibreHardwareMonitor or OpenHardwareMonitor with WMI enabled.

## Frontend

Run from `frontend/`:

```bash
npm install
npm start
```

Defaults:
- Frontend: `http://localhost:4200`
- Backend API: `http://localhost:8080`
- Backend WS: `ws://localhost:8080`

Backend URL config is in:
- `frontend/src/environments/environment.ts`

## Build Windows Executable

From the project root, run one of the following:

```powershell
./build-windows.ps1
```

or:

```bat
build-windows.bat
```

What this does:
- Builds the Angular frontend
- Copies the Angular `browser/` output into the Go embedded web UI root
- Builds the backend as a Windows executable
- Opens the app in the default browser unless `OPEN_BROWSER=false`

Output paths:
- Backend EXE: `release/check-hardware-windows.exe`
- Frontend static files: `release/frontend-dist/`
- Embedded web UI source: `backend/internal/webui/static/`

Runtime note:
- The executable serves the bundled Angular UI on `http://localhost:8080`
- Set `OPEN_BROWSER=false` to stop auto-opening the browser
