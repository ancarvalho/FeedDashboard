# Twitch Categories Widget

## Overview
The **Twitch Categories** widget tracks the top games or categories on Twitch by viewer count. It's useful for spotting trends or monitoring specific categories.

## Features
- **Top Games**: Automatically fetches the most watched categories.
- **Exclusion**: Filter out categories you don't care about (e.g., "Just Chatting").
- **New Releases**: Highlights games released in the last 2 weeks with a "NEW" badge.
- **Tags**: Displays up to 2 tags per category (e.g., "FPS", "Shooter").

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `exclude_games` | Text | Comma-separated slugs to hide. | - |
| `limit` | Number | Number of categories. | `10` |

## Implementation Details

### Data Source
- **API**: Twitch GQL (`BrowsePage_AllDirectories` operation). This provides data identical to the Twitch "Browse" page.

### Logic
- **Image Resizing**: The API returns a large template URL for box art. The widget replaces dimensions with `144x192` for optimized loading.
- **New Detection**: Checks `originalReleaseDate` against `time.Now()`.
