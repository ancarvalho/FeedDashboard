# Time Hub (Clock) Widget

## Overview
The **Time Hub** is a versatile clock widget that goes beyond simple timekeeping. It features a tabbed interface with a world clock, a countdown timer, and a persistent alarm manager.

## Features
- **World Clock**: Displays current time and date for a specific timezone (or browser local time).
- **Timer**: A built-in countdown timer with Start/Pause/Reset controls.
- **Alarms**: Create multiple persistent alarms.
    - Alarms are saved to the database.
    - Visual and auditory alerts when an alarm triggers.
- **Tabbed UI**: Switch between Clock, Timer, and Alarm views seamlessly.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `timezone` | Select | Timezone to display (e.g., `Local`, `UTC`, `America/New_York`). | `Local` |
| `format` | Select | Time format: `12h_seconds`, `24h_no_seconds`, etc. | `12h_seconds` |

## Implementation Details

### Client-Side Logic (`clock.js`)
- **Ticking**: The clock does *not* rely on server-side rendering for every second. `clock.js` updates the DOM every second based on the configured timezone.
- **Event Bus**: Uses a custom `time:second` or `time:minute` event dispatched by `static/js/time_dispatcher.js` (implied) or internal intervals to trigger updates efficiently across all clock widgets.
- **Timer**: Entirely client-side logic for the countdown.
- **Alarms**:
    - The list of alarms is rendered by the server (data source).
    - `clock.js` checks every second if any enabled alarm matches the current time.
    - Uses `sessionStorage` to ensure an alarm doesn't ring repeatedly for the whole minute (simple de-bouncing).
    - Plays `alert.mp3` on trigger.

### Server-Side Logic
- **Interactions**: `add_alarm`, `delete_alarm`, `toggle_alarm`. These update the `ClockData` JSON blob in the DB and broadcast the new HTML (re-rendering the alarm list).

### Styling
- **Responsive**: Uses `clamp()` for font sizes to ensure the time display fits various widget sizes.
- **Tabs**: CSS-based tab switching (controlled by JS toggling classes) inside the widget body.
