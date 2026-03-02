# Notes Widget

## Overview
The **Notes** widget provides a persistent scratchpad for the dashboard. It allows users to create, edit, and manage simple text notes directly from the interface.

## Features
- **CRUD**: Create, Read, Update, Delete notes.
- **Master-Detail View**: A list of notes on one side (or main view) and an editor pane.
- **Instant Save**: Notes are saved to the database via HTMX interactions.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `title` | Text | Widget title. | `My Notes` |

## Implementation Details

### Data Model
- **Storage**: Notes are stored as a JSON array in the database (`widget_specific_data` table).
```go
type NoteItem struct {
    ID        string    `json:"id"`
    Title     string    `json:"title"`
    Content   string    `json:"content"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

### Client-Side Logic (`notes.js`)
- **State Management**: The widget keeps a local copy of the notes data (injected via a `<script type="application/json">` tag) to allow fast switching between the "List" view and "Detail/Edit" view without needing a server round-trip for reading.
- **View Switching**: JS handles hiding/showing the list pane vs. the detail pane.

### Server-Side Logic
- **Interactions**:
    - `save_note`: Updates the JSON blob.
    - `delete_note`: Removes the item.
    - Both broadcast the full widget HTML to ensure all clients are synced.
