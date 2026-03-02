# To-Do Widget

## Overview
The **To-Do** widget is a straightforward checklist for tracking tasks.

## Features
- **Task Management**: Add, toggle (complete), and delete tasks.
- **Clear Completed**: One-click button to remove all finished tasks.
- **Progress**: Visual styling for completed items (strikethrough).

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `title` | Text | List Title. | `To-Do List` |

## Implementation Details

### Data Storage
- **Schema**: Stored as a JSON array in the DB.
```go
type ToDoItem struct {
    ID        string `json:"id"`
    Task      string `json:"task"`
    Completed bool   `json:"completed"`
}
```

### Logic
- **HTMX**: All interactions (`add_item`, `toggle_item`, `delete_completed`) are server-side.
- **Sorting**: Completed items are automatically moved to the bottom of the list.
- **Client-Side**: `todo.js` handles the simple "Add" form toggle animation.
