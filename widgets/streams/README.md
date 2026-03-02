# Live Streams Widget

## Overview
The **Live Streams** widget monitors channels across **Twitch**, **YouTube**, and **Kick** to see who is currently live.

## Features
- **Multi-Platform**: Unified list for all three major streaming platforms.
- **Aggregation**: Group multiple platform handles for the same streamer into a single row.
- **Live Status**: Shows viewer count (summed across platforms), uptime, and category/game being played.
- **Offline Support**: Optionally lists offline channels (greyed out).
- **Previews**: Hovering over a platform icon shows a thumbnail preview of that specific stream.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `channels_input` | Textarea | List: `platform:id` or `p1:id;p2:id`. | (Defaults) |
| `sort_by` | Select | `default`, `live`, `viewers`. | `live` |
| `limit` | Number | Max streamers to display. | `25` |

## Implementation Details

### Multi-Stream Aggregation
Streamers who stream on multiple platforms simultaneously can be grouped by separating their handles with a semicolon (`;`).
Example: `twitch:shroud;youtube:UCdyqfafZghthfS606vVf9og`

The widget prioritizes metadata (name, category, uptime) using the following hierarchy:
1. **Twitch** (Live)
2. **Kick** (Live)
3. **YouTube** (Live)
4. **Twitch** (Offline)
5. **Kick** (Offline)
6. **YouTube** (Offline)

Viewer counts are summed across all live platforms in the group.

### Data Fetching
- **Twitch**: Uses the GQL (GraphQL) endpoint used by the Twitch frontend to get robust status data without needing a developer App Access Token (though a Client-ID is used).
- **YouTube**: Scrapes the channel ` /live` page for `ytInitialData` JSON to bypass quota-heavy Data API v3 limits. This is a "grey" method but effective for personal use.
- **Kick**: Uses the unofficial v2 API (`/api/v2/channels/<slug>`).

### Logic
- **Concurrency**: All platforms and channels are checked in parallel.
- **Aggregation**: Results are normalized into `StreamerGroup` structs containing multiple `ChannelInfo` items.
