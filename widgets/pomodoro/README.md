# Pomodoro Timer Widget

## Overview
The **Pomodoro Timer** widget helps you stay productive using the Pomodoro Technique. It alternates between focus sessions and short/long breaks.

## Features
- **Timer**: Configurable countdown timer.
- **States**: Focus, Short Break, Long Break.
- **Session Tracking**: Visual dots indicate completed sessions towards a long break.
- **Notifications**: Audio alert and browser notification when a session ends.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `focus_duration` | Number | Minutes for focus. | `25` |
| `short_break_duration` | Number | Minutes for short break. | `5` |
| `long_break_duration` | Number | Minutes for long break. | `15` |
| `sessions_until_long_break` | Number | Sessions before long break. | `4` |

## Implementation Details

### Client-Side Logic (`pomodoro.js`)
- **State**: Manages the timer state (running, paused, time left) locally in the browser.
- **Logic**:
    - Counts down every second.
    - On zero, it plays the sound, sends a notification, and switches the state (Focus -> Break).
    - Updates the DOM classes (e.g., `.state-focus`, `.state-break`) to change colors.
- **Persistence**: Currently, the timer state is ephemeral (resets on reload), but the *configuration* is persistent server-side.

### Rendering
- **Template**: `pomodoro.templ` renders the initial HTML structure with data attributes for the configured durations.
