# DNS Stats Widget

## Overview
The **DNS Stats** widget aggregates and visualizes query statistics from popular self-hosted DNS sinkholes. It supports Pi-hole (v5 and v6), AdGuard Home, and Technitium DNS.

## Features
- **Unified Interface**: Consistent display regardless of the backend service.
- **Key Metrics**: Displays Total Queries, Blocked Percentage, and Top Blocked Domains.
- **Visualizations**:
    - **Bar Chart**: 8-bar graph showing query volume and blocked ratio over the last 24 hours (grouped in 3-hour buckets).
    - **Top Domains**: Expandable list of the most frequently blocked domains.
- **Authentication**: Supports token-based or password-based auth depending on the service.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `service` | Select | Backend type: `pihole`, `pihole-v6`, `adguard`, `technitium`. | `pihole` |
| `url` | URL | Base URL of the instance. | - |
| `password` | Password | Required for Pi-hole v6 and AdGuard. | - |
| `token` | Text | API Token for Pi-hole v5 and Technitium. | - |
| `hide_graph` | Checkbox | Hide the bar chart. | `false` |

## Implementation Details

### Adapters
The `Update` method switches on the `service` type to call specific fetch functions in `fetch.go`:
- **Pi-hole v5**: Uses `?summaryRaw`, `?overTimeData10mins`, and `?topItems` endpoints.
- **Pi-hole v6**: Uses the new REST API (`/api/stats/summary`, `/api/history`). It handles session creation (`POST /api/auth`) and session ID management automatically.
- **AdGuard Home**: Uses `/control/stats`.
- **Technitium**: Uses `/api/dashboard/stats/get`.

### Data Normalization
All fetchers map their specific JSON responses to a common `DnsStats` struct:
```go
type DnsStats struct {
    TotalQueries   int
    BlockedPercent int
    Series         []DnsStatsSeries // Normalized to 8 bars
    // ...
}
```
This allows the `dns_stats.templ` template to be completely agnostic of the backend source.

### Graph Logic
The widget normalizes time-series data (which varies wildly between APIs—10min intervals, 1h intervals, etc.) into exactly **8 bars** representing the last 24 hours. This aggregation logic happens in the `fetch*` functions.
