# OSS Insight Widget

## Overview
The **OSS Insight** widget displays trending open-source repositories from GitHub, powered by the OSS Insight API. It's great for discovering new tools and libraries.

## Features
- **Trending Metrics**: Shows Stars and Forks for the selected period.
- **Filtering**: Filter by programming language (e.g., `go`, `rust`, `javascript`).
- **Time Periods**: View trends for the past 24 hours, week, or month.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `period` | Select | `past_24_hours`, `past_7_days`, `past_28_days`. | `past_24_hours` |
| `language` | Text | Primary language filter (optional). | - |
| `limit` | Number | Number of repos to fetch. | `10` |

## Implementation Details

### Data Source
- **API**: `https://api.ossinsight.io/v1/trends/repos/`
- **Parameters**: Passes `period` and `language` as query params.

### Rendering
- **Template**: `ossinsight.templ`.
- **Layout**: List view with metadata (stars/forks icons).
- **Links**: Direct links to the GitHub repositories.
