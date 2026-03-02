# Repository Widget

## Overview
The **Repository** widget provides a deep dive into the activity of a *single* Git repository (GitHub or GitLab). Unlike the Releases widget, this focuses on development activity: Pull Requests, Issues, and Commits.

## Features
- **Stats**: Stars, Forks, Open Issues/PR counts.
- **Recent Activity**: Lists recent commits with messages and authors.
- **Work Management**: Lists open Pull/Merge Requests and Issues.
- **Cross-Platform**: Supports GitHub and GitLab.

## Configuration
| Field | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `repository_identifier` | Text | `github:owner/repo` or `gitlab:owner/repo`. | - |
| `github_token` | Password | Auth token. | - |
| `gitlab_token` | Password | Auth token. | - |
| `pull_requests_limit` | Number | Count to show. | `3` |
| `issues_limit` | Number | Count to show. | `3` |
| `commits_limit` | Number | Count to show. | `5` |

## Implementation Details

### Data Fetching
- **Concurrency**: Uses `sync.WaitGroup` inside `fetch.go` to fetch Repo Details, PRs, Issues, and Commits in **parallel** for a single widget update. This significantly reduces load time compared to sequential requests.
- **APIs**:
    - GitHub REST API v3.
    - GitLab REST API v4.

### Rendering
- **Template**: `repository.templ` adapts labels based on the source (e.g., "Pull Requests" vs. "Merge Requests").
- **Links**: Generates deep links to specific commits (`/commit/sha`) or issues (`/issues/123`).
