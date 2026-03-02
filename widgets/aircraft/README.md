# Aircraft Tracker Widget

## Overview
The **Aircraft Tracker** widget provides real-time monitoring of aircraft within a specific geographic area. It visualizes essential flight data such as callsign, origin country, altitude, and velocity, making it useful for aviation enthusiasts or monitoring local air traffic.

## Features
- **Real-time Tracking**: Fetches live data from the OpenSky Network.
- **Directional Indicators**: Displays an arrow rotated to match the aircraft's true track (heading).
- **Vertical Movement**: Visual indicators for climbing or descending aircraft.
- **Status**: Highlights if an aircraft is currently on the ground.
- **Unit Conversion**: Supports both Metric (meters, km/h) and Imperial (feet, mph) units.

## Configuration
The widget can be configured with the following parameters:

| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `center_lat` | Number | Latitude of the center point for the search radius. | `47.3769` (Zurich) |
| `center_lon` | Number | Longitude of the center point. | `8.5417` |
| `radius_km` | Number | The radius around the center point to scan (in kilometers). | `150` |
| `units` | Select | Display units: `metric` or `imperial`. | `metric` |
| `sort_by` | Select | Criteria to sort the list: `altitude` or `velocity`. | `altitude` |

## Implementation Details

### Data Source
- **API**: [OpenSky Network API](https://opensky-network.org/apidoc/) (`GET /api/states/all`).
- **Bounding Box**: The user provides a center point and radius. The `Update` method calculates a bounding box (`lamin`, `lomin`, `lamax`, `lomax`) using the `geo_helpers.go` utility to query the API efficiently.

### Update Logic
- **Interval**: Defaults to **2 minutes**. This is respectful of OpenSky's rate limits for anonymous users.
- **Fetching**: Uses `utils.NewParallelRequestManager` (even for a single request) to handle timeouts and JSON decoding in a standardized way.

### Rendering
- **Template**: `aircraft.templ` renders the list.
- **Styling**: `aircraft.css` provides a compact list view with flexbox layouts for the aircraft details.
- **Icons**: Uses `arrow-up` rotated via inline CSS `transform: rotate(Ndeg)` to show direction.

### Data Model
Stored in the `widget_aircraft_widget_data` table.
```go
type AircraftData struct {
    CenterLat   float64        `json:"center_lat" db:"center_lat"`
    // ... config fields
    Aircraft    []AircraftInfo `json:"aircraft" db:"aircraft"` // Stored as JSON
    LastFetched time.Time      `json:"last_fetched" db:"last_fetched"`
}
```
