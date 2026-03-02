# Site Monitor Widget

## Overview
The **Site Monitor** widget is a simple uptime checker. It periodically pings a list of websites to ensure they are reachable and measures their response time.

## Features
- **Status Checks**: Checks HTTP status codes (success vs. error).
- **Response Time**: measures latency.
- **Custom Icons**: Assign icons (from the internal icon set) to each site.
- **Compact Mode**: A smaller view for monitoring many sites at once.
- **Fail-only Mode**: Option to only show sites that are down or slow.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `sites` | Textarea | Config list: `URL;Title;Icon;Timeout`. | (Default list) |
| `style` | Select | `default` or `compact`. | `default` |
| `show_failing_only` | Checkbox | Hide healthy sites. | `false` |

## Implementation Details

### Parsing
- The configuration is text-based (CSV-like with semicolons). `parseSitesFromDelimitedText` in `monitor_service.go` handles this, providing defaults for missing fields.

### Monitoring Logic
- **Parallelization**: Uses `utils.NewParallelManager` to check all sites concurrently.
- **Request**: Sends a standard `GET` request (or HEAD could be optimized, but GET is used here) with a configured timeout.
- **Status Logic**:
    - 2xx/3xx = OK (Green).
    - Timeout/Network Error/4xx/5xx = Error (Red).

### Rendering
- **Template**: `monitor.templ`.
- **Icons**: Rendered using the `templates/icons` helper.
