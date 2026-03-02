# Bookmarks Widget

## Overview
The **Bookmarks** widget acts as a simple, quick-access speed dial for your favorite websites. It allows users to add, remove, and click through to URLs directly from the dashboard.

## Features
- **CRUD Operations**: Add and delete bookmarks directly from the widget UI.
- **Favicon Fetching**: Automatically retrieves high-quality favicons using DuckDuckGo's icon service.
- **Minimalist UI**: Clean list or grid layout (depending on CSS) with hover controls.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `title` | Text | Optional title for the widget header. | `My Bookmarks` |

## Implementation Details

### Data Storage
- **Data**: Stored as a JSON blob in the database within the `widget_specific_data` table.
```go
type BookmarkItem struct {
    ID         string `json:"id"`
    Title      string `json:"title"`
    URL        string `json:"url"`
    FaviconURL string `json:"favicon_url"`
}
```

### Interactions
- **`add_bookmark`**:
    - Parses the input URL (adds `https://` if missing).
    - Generates a unique ID.
    - Uses `https://icons.duckduckgo.com/ip3/<domain>.ico` for the favicon.
    - Saves to DB and broadcasts the update.
- **`delete_bookmark`**: Removes the item by ID and saves.

### Client-Side Logic
- `bookmarks.js` handles the toggling of the "Add Bookmark" form (expanding/collapsing the footer area) to keep the UI clean.
