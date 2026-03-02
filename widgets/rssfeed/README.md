# RSS Feed Widget

## Overview
The **RSS Feed** widget is a powerful news aggregator. It can consume multiple RSS or Atom feeds, merge them into a single timeline, and display them in various layouts.

## Features
- **Multi-Feed**: Aggregate news from unlimited sources.
- **Layouts**:
    - **Simple List**: Compact titles.
    - **Detailed List**: Includes descriptions and thumbnails.
    - **Horizontal Cards**: Carousel of news cards.
- **Sorting**: Merges and sorts all items by publication date (unless preserved order is requested).
- **Sanitization**: Cleans up HTML descriptions for safe display.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `feed_urls` | Textarea | Comma-separated URLs. | - |
| `style` | Select | `list`, `detailed-list`, `horizontal-cards`. | `list` |
| `limit` | Number | Total items to fetch/keep. | `15` |
| `preserve_order` | Checkbox | Keep original feed order (no sort). | `false` |

## Implementation Details

### Library
- Uses [gofeed](https://github.com/mmcdole/gofeed) for robust parsing of various RSS/Atom formats.

### Logic
- **Parallel Fetching**: Each feed URL is fetched concurrently.
- **Merging**: Results are combined into a single slice.
- **Image Extraction**: Tries to find an image in `<media:thumbnail>`, `<enclosure>`, or the channel image as a fallback.
- **Sanitization**: `sanitizeFeedDescription` strips HTML tags to prevent UI breakage from rich-text feeds.
