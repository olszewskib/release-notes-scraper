# GitHub Release Notes Scraper

A simple Go tool to fetch and display release notes from GitHub repositories using the GitHub REST API.

## Features

- Fetch releases from any public GitHub repository
- Support for GitHub personal access tokens (for higher rate limits and private repos)
- Pagination support
- Filter releases by tag name using regex patterns
- Filter releases by semantic version range (min/max version)
- Display release information including tag name, title, publish date, and full release notes

## Installation

### Using go install (recommended)

```bash
go install github.com/olszewskib/release-notes-scraper@latest
```

This will install the `release-notes-scraper` binary to your `$GOPATH/bin` directory. Make sure `$GOPATH/bin` is in your `PATH`.

### Building from source

```bash
git clone https://github.com/olszewskib/release-notes-scraper.git
cd release-notes-scraper
go build -o release-notes-scraper
```

## Usage

### Basic usage

```bash
release-notes-scraper -repo owner/repo
```

### Examples

Fetch releases from flux2:
```bash
release-notes-scraper -repo fluxcd/flux2
```

Fetch with authentication (higher rate limits):
```bash
release-notes-scraper -repo kubernetes/kubernetes -token YOUR_GITHUB_TOKEN
```

Or use environment variable:
```bash
export GITHUB_TOKEN=your_token_here
release-notes-scraper -repo fluxcd/flux2
```

Limit results:
```bash
release-notes-scraper -repo fluxcd/flux2 -per-page 10 -max-pages 2
```

Filter by tag name (regex):
```bash
release-notes-scraper -repo prometheus-community/helm-charts -tag-filter '^prometheus-pushgateway-.*'
```

Filter by version range:
```bash
release-notes-scraper -repo fluxcd/flux2 -min-version '2.7.0' -max-version '2.7.5'
```

Combine filters:
```bash
release-notes-scraper -repo prometheus-community/helm-charts \
  -tag-filter '^prometheus-pushgateway-.*' \
  -min-version '3.5.0' \
  -max-version '3.6.0'
```

## Command-line Options

- `-repo` (required): GitHub repository in format `owner/repo`
- `-token`: GitHub personal access token (optional, can also use `GITHUB_TOKEN` env var)
- `-per-page`: Number of releases per page, max 100 (default: 30)
- `-max-pages`: Maximum number of pages to fetch, 0 = all (default: 0)
- `-tag-filter`: Filter releases by tag name using regex pattern (e.g., `'^prometheus-pushgateway-.*'`)
- `-min-version`: Minimum semantic version to include (e.g., `'3.5.0'`)
- `-max-version`: Maximum semantic version to include (e.g., `'3.6.0'`)

## API Rate Limits

- **Without authentication**: 60 requests per hour
- **With authentication**: 5,000 requests per hour

For better rate limits, create a GitHub personal access token at:
https://github.com/settings/tokens

## API Documentation

This tool uses the GitHub REST API:
https://docs.github.com/en/rest/releases/releases?apiVersion=2022-11-28#list-releases
