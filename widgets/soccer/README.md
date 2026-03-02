# Soccer Scores Widget

## Overview
The **Soccer Scores** widget brings live football/soccer results to your dashboard. It is built on the same robust engine as the Basketball widget but tailored for soccer mechanics.

## Features
- **Live Events**: Shows goals, red/yellow cards, and penalties in a timeline view.
- **Detailed Stats**: Possession, Shots, On Target, Corners, Fouls.
- **Match Status**: Live clock, Halftime/Fulltime indicators.
- **Odds**: Moneyline odds for Home/Draw/Away.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `league_ids` | Text | Comma-separated league slugs (e.g., `eng.1` for Premier League, `bra.1` for Brasileirão). | `bra.1, ...` |
| `show_live_stats` | Checkbox | Automatically expand stats for in-progress games. | `false` |

## Implementation Details

### Data Source
- **API**: ESPN hidden API (`/sports/soccer/<league>/scoreboard`).
- **Parsing**: Handles complex nested JSON for "Competitions", "Events" (goals/cards), and "Statistics".

### Rendering
- **Timeline**: `MatchDetails` templ component renders a visual timeline of events (goals, cards) distinguishing between Home and Away sides.
- **Icons**: Specific CSS classes (`.card-icon.yellow`, `.card-icon.red`) render booking cards.
