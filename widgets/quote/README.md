# Motivational Quote Widget

## Overview
The **Motivational Quote** widget adds a touch of inspiration to your dashboard. It displays a random quote from a predefined collection or external source.

## Features
- **Simplicity**: Clean typography.
- **Refresh**: Manual refresh button to get a new quote immediately.
- **Auto-Update**: Refreshes periodically (default 1 hour).

## Configuration
*No user-configurable fields currently.*

## Implementation Details

### Data Source
- **Local**: Currently uses a hardcoded list of quotes in `quote_service.go` (`fetchRandomQuote`).
- **Logic**: Randomly selects a quote from the slice on each update.

### Interactions
- **`refresh_quote`**: Triggers an immediate update via HTMX, fetching a new random quote and replacing the widget content.
