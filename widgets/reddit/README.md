# Reddit Widget

## Overview
The **Reddit** widget allows you to follow a specific subreddit directly from your dashboard. It displays a list of recent or top posts with support for thumbnails.

## Features
- **Sorting**: View `Hot`, `New`, or `Top` posts.
- **Time Filters**: For "Top" posts, filter by day, week, month, year, or all time.
- **Thumbnails**: Toggleable thumbnails for image/video posts.
- **Collapsible**: Hides excess posts behind a "Show More" button.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `subreddit` | Text | The subreddit name (without `r/`). | - |
| `sort_by` | Select | `hot`, `new`, `top`. | `hot` |
| `top_period` | Select | `day`, `week`, `month`, etc. (if Sort By is Top). | `day` |
| `limit` | Number | Number of posts to fetch. | `15` |
| `show_thumbnails` | Checkbox | Display post thumbnails. | `true` |

## Implementation Details

### Data Source
- **API**: Reddit JSON API (`https://www.reddit.com/r/<subreddit>/<sort>.json`).
- **Headers**: Sets a custom `User-Agent` to avoid rate limiting/blocking by Reddit.

### Logic
- **Unescaping**: Uses `html.UnescapeString` to handle Reddit's encoded titles and URLs.
- **Thumbnails**: Filters out placeholder thumbnails like `self`, `default`, or `nsfw`.

### Rendering
- **Template**: `reddit.templ`.
- **Styling**: Card-based layout with metadata (score, time).
