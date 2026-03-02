# Crypto Tracker Widget

## Overview
The **Crypto Tracker** monitors cryptocurrency prices, changes, and volumes across multiple exchanges (Binance, Coinbase, Bybit). It features real-time data fetching and visual sparklines to track price trends.

## Features
- **Multi-Exchange**: Fetch data from different sources by prefixing symbols (e.g., `binance:BTCUSDT`, `coinbase:ETH-USD`).
- **Sparklines**: Auto-generated SVG charts showing price history.
- **Flexible Sorting**: Sort by change %, volume, or alphabetical order.
- **History**: Maintains a rolling history of price points (persisted in DB) to render the charts.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `symbols_text` | Textarea | One symbol per line. Format: `source:SYMBOL`. | `binance:BTCUSDT`... |
| `max_price_points` | Number | How many historical points to keep for the chart. | `30` |
| `sort_by` | Select | Sorting criteria (e.g., `change_desc`, `volume`). | `default` |
| `collapse_after` | Number | Items to show before "Show More". | `5` |

## Implementation Details

### Data Source
- **Fetching**: `fetch.go` parses the input text and spawns parallel requests to the respective public APIs.
    - **Binance**: `GET /api/v3/ticker/24hr`
    - **Coinbase**: `GET /v2/prices/.../spot`
    - **Bybit**: `GET /v5/market/tickers`
- **History Management**: The `Update` method merges new price data with existing `PricePoints` from the previous state. It acts as a circular buffer (appending new, slicing old) to build the chart history over time without needing a time-series database.

### Rendering
- **Sparklines**: Uses `utils.GenerateSparklineSVG` to create a lightweight `<polyline>` SVG based on the `PricePoints` slice.
- **Icons**: Fetches icons dynamically from `jsdelivr` (cryptocurrency-icons) based on the base asset symbol.
