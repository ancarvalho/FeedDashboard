# Basketball Scores Widget

## Overview
The **Basketball Scores** widget tracks live and recent games from various leagues (NBA, WNBA, etc.) using data from ESPN. It provides real-time scores, game status, and detailed team statistics.

## Features
- **Multi-League Support**: Track multiple leagues (e.g., `nba, wnba`) simultaneously.
- **Date Navigation**: Interactive buttons to view scores for yesterday, today, tomorrow, or any adjacent date.
- **Live Updates**: Shows live game clocks and quarter/period status.
- **Detailed Stats**: Expandable view for match details showing comparison bars for FG%, 3PT%, Rebounds, Assists, etc.
- **Popovers**: Hover over games to see venue information and betting odds.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `league_ids` | Text | Comma-separated list of ESPN league slugs (e.g., `nba`, `mens-college-basketball`, `all`). | `nba` |

## Implementation Details

### Data Source
- **API**: ESPN hidden API (`https://site.api.espn.com/apis/site/v2/sports/basketball/<league>/scoreboard`).
- **Fetching**: `fetch.go` uses `utils.NewParallelManager` to fetch multiple leagues concurrently. Results are aggregated and sorted by game time.

### Interactions
- **Change Date**: The widget handles `change_date` interactions (Next/Prev/Today).
    - The new date is calculated server-side.
    - Data is re-fetched for the new date.
    - The widget uses HTMX Out-of-Band (OOB) swaps to update the UI without a full page reload.

### Rendering
- **Template**: `basketball.templ`
- **Logic**: Uses `templ.KV` for dynamic classes (e.g., styling the winner, hiding/showing stats).
- **Charts**: Simple CSS-based bar charts for comparing team stats in the expanded detail view.

### Known Issues / Notes
- The "All" option attempts to fetch a general scoreboard, but specific league slugs are more reliable.
