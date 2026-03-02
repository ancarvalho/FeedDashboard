# Change Detection Widget

## Overview
The **Change Detection** widget integrates with a self-hosted [changedetection.io](https://changedetection.io/) instance. It displays a list of monitored pages and their last change time, allowing you to keep track of updates from your dashboard.

## Features
- **Integration**: Connects to the changedetection.io API using an API key.
- **Selective Sync**: Can fetch all watches or a specific subset defined by UUIDs.
- **Collapsible List**: Automatically hides items beyond a configured limit to save space.
- **Direct Links**: Links directly to the monitored URLs.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `instance_url` | URL | The base URL of your changedetection.io instance. | `https://www.changedetection.io` |
| `token` | Password | Your API Key (found in Settings -> API). | - |
| `watch_uuids` | Textarea | Comma-separated list of Watch UUIDs. Leave empty to fetch all. | - |
| `limit` | Number | Maximum number of watches to fetch/store. | `10` |
| `collapse_after` | Number | Number of items to show before the "Show More" button. | `5` |

## Implementation Details

### Data Source
- **API**: Uses `GET /api/v1/watch` (for list) and `GET /api/v1/watch/<uuid>` (for details).
- **Fetching Strategy**:
    1. If no UUIDs are provided, it first fetches the full list of UUIDs.
    2. It then performs **parallel requests** (using `utils.NewParallelManager`) to fetch details for each UUID.
    3. The `Update` method returns partial data if some requests fail but others succeed, ensuring the widget isn't empty due to a single error.

### Logic
- **Sorting**: Watches are sorted by `LastChanged` (descending) to show the most recent activity first.
- **Fallback**: If `LastChanged` is 0 (never changed), it falls back to `DateCreated`.
