# Gas Price Widget

## Overview
The **Gas Price** widget tracks network fees for major blockchains (Ethereum, Bitcoin, Solana). It helps users time their transactions to save money.

## Features
- **Multi-Chain**: Supports Ethereum, Bitcoin, and Solana.
- **Fee Tiers**: Displays Low, Average, and High fee estimates.
- **Cost Estimation**: Calculates the approximate USD cost for a standard transaction (e.g., ETH transfer, BTC transfer).
- **Time Estimates**: Shows expected confirmation times.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `networks_csv` | Text | Comma-separated list of networks (e.g., `ethereum, bitcoin`). | `ethereum...` |

## Implementation Details

### Data Sources
- **Ethereum**: Etherscan API (`gastracker`).
- **Bitcoin**: Mempool.space API (`fees/recommended`).
- **Solana**: Solana JSON RPC (`getRecentPrioritizationFees`).
- **Prices**: CoinGecko API (to convert fees to USD).

### Logic
- **Parallel Fetching**: Uses `utils.NewParallelManager` to fetch gas data for all configured networks simultaneously.
- **Calculations**:
    - **ETH**: Uses standard gas limit (21,000) * Gwei price * ETH Price.
    - **BTC**: Uses standard vBytes (140) * sat/vB * BTC Price.
    - **SOL**: Uses compute units (200,000) * micro-lamports.

### Rendering
- **Template**: `gasprice.templ`.
- **Styling**: Cards with a "Low/Average/High" layout. The "Average" tier is highlighted prominently.
