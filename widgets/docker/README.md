# Docker Containers Widget

## Overview
The **Docker Containers** widget provides a dashboard view of your Docker containers. It connects to the Docker engine (via Unix socket or TCP) to list containers, their status, and their hierarchy.

## Features
- **Live Status**: Shows if containers are Running, Paused, Exited, or Unhealthy.
- **Grouping**: Supports grouping containers (e.g., stacks) using labels.
- **Smart Label Parsing**:
    - `org.opencontainers.image.title`: Overrides display name.
    - `org.opencontainers.image.url`: Makes the container name clickable.
    - `glance.hide`: Hides specific containers.
    - `glance.parent`: Groups containers under a parent.
- **Popovers**: Hovering over a container icon reveals detailed info and child containers (if grouped).

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `sock_path` | Text | Path to socket (`unix:///var/run/docker.sock`) or TCP URL (`tcp://host:2375`). | `/var/run/docker.sock` |
| `running_only` | Checkbox | Hide stopped/exited containers. | `false` |
| `format_container_names` | Checkbox | Auto-format names (e.g., "my-container" -> "My Container"). | `true` |

## Implementation Details

### Connection
- **Transport**: Uses Go's `http.Client` with a custom `DialContext` to connect to the Unix socket.
- **API**: Queries the Docker Engine API (`/containers/json?all=true`).

### Label Logic
The widget relies heavily on parsing Docker labels to enhance the UI.
- **Parent/Child**: The `fetch.go` logic iterates through all containers. If a container has a `parent` label, it is added to the `Children` slice of the parent container found by ID/Name.
- **Icons**: Can be customized via labels. Defaults to `brand-docker`.

### Rendering
- **Icons**: Uses the `templates/icons` package. Status colors (green for running, yellow for paused, red for error) are applied dynamically in `docker.templ`.
