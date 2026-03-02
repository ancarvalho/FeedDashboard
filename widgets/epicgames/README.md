# Epic Games Free Games Widget

## Overview
The **Epic Games** widget tracks the weekly free game promotions from the Epic Games Store. It displays games that are currently free to claim and upcoming promotions.

## Features
- **Promotion Tracking**: Distinguishes between "Free Now" and "Coming Soon".
- **Visual Cards**: Displays high-quality game artwork.
- **Direct Links**: Click to go straight to the store page to claim the game.
- **Date Parsing**: Shows the claim window (e.g., "Free until Jan 5").

## Configuration
*This widget has no specific configuration options. It automatically fetches the global free games feed.*

## Implementation Details

### Data Source
- **API**: `https://store-site-backend-static.ak.epicgames.com/freeGamesPromotions`
- **Logic**: The API returns a large catalog. The `fetch.go` logic filters this list:
    - **Current**: Price is 0 and discount is active (`DiscountPercentage == 0` implies 100% off in their specific data structure logic usually, or explicit price check).
    - **Upcoming**: Has `UpcomingPromotionalOffers`.
- **Image Selection**: The API provides many image formats. The logic prioritizes `OfferImageWide` then `Thumbnail`.

### Rendering
- **Template**: `epicgames.templ`.
- **Styling**: Uses a responsive grid (`grid-template-columns: repeat(auto-fill, minmax(200px, 1fr))`) to display game cards.
- **Badges**: Overlays "FREE NOW" or "COMING SOON" badges on the images.
