# Markets Widget

## Overview
The **Markets** widget tracks financial data such as stocks, currencies (Forex), and indices. It uses Yahoo Finance data to provide current prices, percentage changes, and trend charts.

## Features
- **Symbol Support**: Supports any symbol available on Yahoo Finance (e.g., `AAPL`, `EURUSD=X`, `^GSPC`, `BTC-USD`).
- **Sparklines**: Visualizes the 1-month price trend with an SVG sparkline.
- **Currency Awareness**: Automatically detects and displays the correct currency symbol ($, €, etc.).
- **Collapsible**: Hides items beyond a configurable limit.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `symbols_csv` | Textarea | Comma-separated list of symbols. | `AAPL, ...` |
| `sort_by` | Select | `default`, `change` (%), `absolute-change`. | `default` |
| `chart_data_points` | Number | Resolution of the sparkline (days). | `21` |
| `collapse_after` | Number | Items to show before "Show More". | `5` |

## Implementation Details

### Data Source
- **API**: Yahoo Finance Chart API (`v8/finance/chart`).
- **Parallel Fetching**: Uses `utils.NewParallelRequestManager` to fetch data for all symbols concurrently.

### Sparklines
- The backend (`helper.go`) retrieves historical close prices.
- `utils.GenerateSparklineSVG` converts these numbers into an SVG polygon points string.
- This lightweight approach avoids heavy client-side charting libraries.

### Rendering
- **Template**: `markets.templ`.
- **Styling**: Uses Flexbox rows. Positive/Negative changes are colored Green/Red via CSS classes.
