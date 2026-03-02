# Videos Widget

## Overview
The **Videos** widget aggregates recent uploads from YouTube channels or playlists. It's designed to create a personalized video feed without the algorithmic noise of YouTube's homepage.

## Features
- **Channels & Playlists**: Support for both Channel IDs (`UC...`) and Playlist IDs (`PL...`).
- **Layouts**: Carousel, Grid, or Vertical List.
- **Shorts Handling**: Option to include or exclude YouTube Shorts (which often clutter feeds).
- **Metadata**: Shows upload time and channel name.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `channels_csv` | Textarea | Comma-separated Channel IDs. | - |
| `playlists_csv` | Textarea | Comma-separated Playlist IDs. | - |
| `include_shorts` | Checkbox | Include Shorts in the feed. | `false` |
| `style` | Select | `carousel`, `grid`, `vertical_list`. | `carousel` |

## Implementation Details

### Data Source
- **RSS**: Uses YouTube's XML RSS feeds (`https://www.youtube.com/feeds/videos.xml?...`). This is a public, no-key-required method to get the latest 15 videos from a channel.
- **Parsing**: `helpers.go` uses `encoding/xml` to parse the Atom feed format.

### Logic
- **Shorts Filtering**:
    - YouTube doesn't strictly separate Shorts in the RSS feed.
    - **Workaround**: If `include_shorts` is false, the widget attempts to fetch from the channel's "Videos" specific playlist (`UULF...`) instead of the main upload playlist (`UU...` or channel feed), which *usually* excludes Shorts. This is handled in `fetchYoutubeChannelUploads`.

### Rendering
- **Template**: `videos.templ`.
- **Performance**: Images are lazy-loaded.
