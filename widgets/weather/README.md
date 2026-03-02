# Weather Widget

## Overview
The **Weather** widget provides a comprehensive current weather and 24-hour forecast visualization.

## Features
- **Visual Chart**: A 24-hour temperature bar chart that visualizes the day's trend.
- **Daylight Cycle**: Background shading on the chart indicates sunrise and sunset times.
- **Precipitation**: Visual indicators (diagonal stripes) on bars where rain/snow is expected.
- **Geocoding**: Automatically finds latitude/longitude from a city name.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `location` | Text | City Name (e.g., "Paris, FR"). | - |
| `units` | Select | `metric` (C) or `imperial` (F). | `metric` |
| `show_area_name` | Checkbox | Show state/province/region. | `false` |

## Implementation Details

### Data Source
- **API**: [Open-Meteo](https://open-meteo.com/). Free, no-key API.
    - Geocoding: `geocoding-api.open-meteo.com/v1/search`.
    - Forecast: `api.open-meteo.com/v1/forecast`.

### Logic
- **Chart Generation**:
    - Fetches 24 hours of hourly data.
    - Groups them into **12 bars** (2-hour blocks) to fit the UI.
    - Calculates a relative scale (`0.0` to `1.0`) for each bar based on the day's min/max temperature to draw the graph dynamically using CSS variables.
- **Sunrise/Sunset**: Maps the API's unix timestamps to the specific column index to render the day/night background gradient.

### Rendering
- **Template**: `weather.templ`.
- **CSS**: Heavily relies on CSS variables (`--weather-bar-height`) for the chart.
