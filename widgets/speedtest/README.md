# Speed Test Widget

## Overview
The **Speed Test** widget allows you to run an internet speed test from your server directly via the dashboard. It tracks history to help identify connectivity issues.

## Features
- **Native Execution**: Runs directly on the server (backend), measuring the *server's* speed, not the client's.
- **Metrics**: Download (Mbps), Upload (Mbps), Ping (ms).
- **History**: Keeps a log of recent tests.
- **On-Demand**: Trigger a test manually via button.

## Configuration
*No specific configuration options. Runs on the host network.*

## Implementation Details

### Library
- Uses [speedtest-go](https://github.com/showwin/speedtest-go).

### Logic
- **Update**: The standard `Update` loop runs periodically (default 1 hour) to build history.
- **Force Update**: The "Start Test" button triggers a specific HTMX POST request (`/force-update`) which bypasses the cache and runs an immediate test.
- **Server Selection**: Automatically picks the closest available Speedtest.net server.

### Persistence
- Results are stored in the `history` JSON array within the widget's data.
