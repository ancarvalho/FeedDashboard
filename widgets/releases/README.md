# Releases Widget

## Overview
The **Releases** widget tracks software releases across multiple platforms (GitHub, GitLab, DockerHub, Codeberg). It's essential for developers or sysadmins keeping track of updates for their tools.

## Features
- **Multi-Platform**: Unified view for GitHub, GitLab, DockerHub, and Codeberg.
- **Latest Versions**: Shows the latest tag/release name and time.
- **Direct Links**: Links to the release notes or commit.
- **Icons**: Automatically displays the source platform's icon.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `repositories_text` | Textarea | List of repos: `[source:]owner/repo`. | `github:gorilla/mux`... |
| `github_token` | Password | Optional token for private repos/rate limits. | - |
| `gitlab_token` | Password | Optional token for GitLab. | - |

## Implementation Details

### Fetching Strategy
- **Parsing**: `parseRepositoryLine` determines the source provider (defaulting to GitHub).
- **Parallel Execution**: Fetches data for all repositories concurrently using `utils.NewParallelManager`.
- **Sources**:
    - **GitHub**: `GET /repos/:owner/:repo/releases/latest`
    - **GitLab**: `GET /projects/:id/releases/permalink/latest`
    - **DockerHub**: `GET /namespaces/:ns/repositories/:repo/tags` (sorts/filters tags).
    - **Codeberg**: Compatible Gitea API.

### Sorting
- **Logic**: Releases are sorted by `TimeReleased` (descending), ensuring the freshest updates appear at the top regardless of the source.
