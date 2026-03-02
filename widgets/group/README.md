# Group Widget

## Overview
The **Group** widget is a structural widget that allows you to organize other widgets into layouts. It acts as a container, supporting tabbed or stacked arrangements.

## Features
- **Recursive Rendering**: Can contain any other widget type.
- **Tabbed Layout**: Displays children in clickable tabs, showing only one at a time.
- **Stacked Layout**: Displays children vertically or in a grid flow within the group's container.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `display_mode` | Select | `tabs` or `stacked`. | `tabs` |

## Implementation Details

### Hierarchy
- **Data**: The `GroupService` uses `s.Store.GetWidgetConfigsByExistingParentID` to find which widgets belong to it.
- **Rendering**:
    - In `Render`, it iterates through its children.
    - It calls the `Render` method of each child widget.
    - The resulting HTML components are embedded into the Group's template (`TabbedLayout` or `StackedLayout`).

### Client-Side Logic
- `group.js` handles the tab switching logic.
- It uses data attributes (`data-tab-index`) to toggle the `.active` class on tab buttons and panels.
- It initializes on `DOMContentLoaded` and after HTMX swaps (`contentSwapped` event) to ensure nested tabs work dynamically.
