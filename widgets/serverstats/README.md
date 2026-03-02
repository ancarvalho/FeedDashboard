# Server Stats Widget

## Overview
The **Server Stats** widget monitors system resources (CPU, RAM, Disk) of the host machine or remote servers running Feed Dashboard.

## Features
- **Hybrid Monitoring**: Monitor the **Local** machine and **Remote** instances in one widget.
- **Visual Bars**: Progress bars for resource usage.
- **Drill-down**: Hover over bars to see detailed metrics (e.g., CPU Temp, Swap usage, specific mount points).
- **Remote Auth**: Securely connect to remote instances via token.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `servers_text` | Textarea | Config block defining servers (semicolon-separated properties). | (Default config) |

### Config Format
```text
type:local; name:My PC; hide-swap:true
type:remote; name:VPS; url:https://vps.example.com; token:secret-token
```

## Implementation Details

### Library
- Uses [gopsutil](https://github.com/shirou/gopsutil) for cross-platform system info gathering.

### Data Source
- **Local**: Calls `Collect()` in `sysinfo.go` directly.
- **Remote**: Calls `fetchRemoteServerInfo` which hits the `/api/sysinfo/all` endpoint of another Feed Dashboard instance.

### Logic
- **Temperature**: Tries to infer the CPU temperature sensor automatically, but can be overridden in config (`cpu-temp-sensor:name`).
- **Mountpoints**: By default, shows all physical partitions. Can be filtered via config.
