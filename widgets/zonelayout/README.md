# Zone Layout Widget

## Overview
The **Zone Layout** is a special "container" widget. It is designed to create vertical columns or specific zones within the grid layout where you can drop *other* widgets.

## Features
- **Vertical Stacking**: Widgets placed inside a Zone Layout stack vertically by default (or wrap based on width).
- **Organization**: Useful for grouping related widgets (e.g., a "Server Health" column with CPU, RAM, and Docker widgets).
- **Drop Target**: Acts as a valid target for the dashboard's drag-and-drop system.

## Configuration
*No specific configuration options. It serves purely as a container.*

## Implementation Details

### Logic
- **Recursive Rendering**: The `Render` method blindly renders whatever child widgets are assigned to it in the database.
- **CSS**: `zone.css` defines a flex container that wraps children.
- **Header Addon**: It injects an "Add Widget" button directly into its own header (`ZoneLayoutHeaderAddon`) to make populating the zone easier.
