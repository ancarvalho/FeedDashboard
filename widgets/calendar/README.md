# Calendar Widget

## Overview
The **Calendar** widget provides a monthly view of events. It allows users to manage their schedule directly from the dashboard, supporting event creation, editing, and deletion.

## Features
- **Month Navigation**: Navigate between months to view past or future events.
- **Event Management**: Add, edit, and delete events with titles, descriptions, and specific dates.
- **Day View**: Click on any day to open a modal listing all events for that specific date.
- **Visual Indicators**: Days with events are highlighted.

## Configuration
*This widget currently has no configurable settings in the settings modal. It relies on user interaction to populate data.*

## Implementation Details

### Data Model
```go
type CalendarEventData struct {
    ID          string `json:"id"`
    Date        string `json:"date"` // Format: YYYY-MM-DD
    Title       string `json:"title"`
    Description string `json:"description"`
    // ...
}
```

### Logic
- **Grid Generation**: The `CalendarGrid` templ component dynamically calculates the days of the month, including "spillover" days from the previous and next months to form a complete 7-column grid.
- **Interactions**:
    - `prev_month` / `next_month`: Updates the `DisplayedMonth` and `DisplayedYear` in the widget's state (persisted to DB) and re-renders the grid.
    - `view_day_events`: Triggers a modal (via `utils.SendOpenModal`) containing the `DayEventsView`.
    - `save_event` / `delete_event`: Standard CRUD operations that update the JSON blob and broadcast changes.

### Dependencies
- **Icons**: Uses internal `icons` package for navigation arrows and UI elements.
- **HTMX**: Heavily relies on HTMX for navigation and modal interactions without page reloads.
