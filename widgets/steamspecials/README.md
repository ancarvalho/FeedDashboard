# Steam Specials Widget

## Overview
The **Steam Specials** widget keeps you updated on the latest discounts from the Steam store.

## Features
- **Discount Highlights**: Prominently displays the discount percentage (e.g., "-50%").
- **Regional Pricing**: Supports different Steam storefront regions (CC).
- **Platform Support**: Icons indicate Windows, macOS, and Linux/SteamOS compatibility.
- **Expiration**: Shows when the deal ends.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `country_code` | Text | Steam Store Country Code (e.g., `us`, `de`, `br`). | `us` |
| `style` | Select | `grid` or `horizontal-cards`. | `grid` |
| `limit` | Number | Number of deals to show. | `12` |

## Implementation Details

### Data Source
- **API**: `https://store.steampowered.com/api/featuredcategories?cc=<code>`
- **Filtering**: The API returns several categories; the widget focuses on the "Specials" category.

### Logic
- **Formatting**: Steam returns prices as integers (cents). `formatPrice` helper converts them to display strings.
- **Sorting**: Deals are sorted by `DiscountPercent` (descending) to show the best savings first.
