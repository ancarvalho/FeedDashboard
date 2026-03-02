# Search Widget

## Overview
The **Search** widget provides a quick entry point to the web. It functions as a search bar that redirects to your preferred search engine and supports custom "bangs" (shortcuts).

## Features
- **Engine Support**: Google, DuckDuckGo, Bing, Kagi, Perplexity, Startpage.
- **Custom Bangs**: Define your own shortcuts (e.g., `!gh` -> GitHub search, `!yt` -> YouTube).
- **Autofocus**: Option to focus the input automatically on page load.
- **Keyboard Shortcut**: Press `S` to focus the search bar (via global shortcut manager).

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `search_engine` | Select | Default engine. | `duckduckgo` |
| `bangs_csv` | Textarea | Custom bangs definition. | `!g, Google, ...` |
| `new_tab` | Checkbox | Open results in new tab. | `true` |

## Implementation Details

### Client-Side Logic (`search.js`)
- **Parsing**: The widget parses the query client-side.
- **Bang Detection**: Checks if the first word matches a defined bang (e.g., `!w`).
- **Redirection**:
    - If a bang is found, it swaps the target URL and uses the rest of the string as the query.
    - If no bang, it uses the default configured engine.
- **DOM**: Data attributes (`data-default-search-url`, `data-new-tab`) pass server-side config to the JS.

### Rendering
- **Template**: `search.templ`.
- **Hidden Data**: Bang definitions are rendered into a hidden `.search-bangs-data` div for the JS to read.
