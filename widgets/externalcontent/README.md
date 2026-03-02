# External Content Widget

## Overview
The **External Content** widget allows you to embed arbitrary web content into your dashboard. It supports both secure iframes and sanitized HTML injection.

## Features
- **IFrame Mode**: Securely embed full pages (e.g., a YouTube video, a Grafana panel).
- **Sanitized HTML**: Fetch HTML, strip scripts (security), and embed it directly. Useful for simple static status pages or widgets from other systems.
- **Customization**: Inject Custom CSS and JS (sandboxed) to modify the appearance of the embedded content.
- **Caching**: Implements short-term in-memory caching (`go-cache`) to prevent overloading the target server on every dashboard refresh.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `url` | URL | The content to fetch/embed. | - |
| `display_mode` | Select | `iframe` (safest), `sanitize`, or `strip_scripts`. | `iframe` |
| `iframe_height` | Number | Height in pixels. | `400` |
| `custom_css` | Textarea | CSS injected into the iframe or page. | - |
| `custom_js` | Textarea | JS executed after load (use with caution). | - |

## Implementation Details

### Security (`bluemonday`)
- **Sanitization**: When not using an iframe, the content is passed through `bluemonday` policies.
    - **Enhanced Policy**: Allows basic formatting and images (`https` only).
    - **Script Stripping Policy**: Removes `<script>`, `<iframe>`, `<object>` but preserves layout tags.

### Data Fetching
- **URL Rewriting**: `utils.RewriteRelativeURLs` ensures that relative links (e.g., `<img src="/logo.png">`) in the fetched HTML point back to the original `url` host, not the dashboard's host.
- **Caching**: Uses `ETag` and `Last-Modified` headers to respect HTTP caching where possible, though the internal cache is the primary mechanism.

### Rendering
- **Template**: `externalcontent.templ` handles the logic of either outputting an `<iframe>` with `srcdoc` (populated with the fetched content + custom CSS/JS) or a raw `<div>`.
