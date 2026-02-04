package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

type Release struct {
	TagName         string    `json:"tag_name"`
	Name            string    `json:"name"`
	Body            string    `json:"body"`
	Draft           bool      `json:"draft"`
	Prerelease      bool      `json:"prerelease"`
	CreatedAt       time.Time `json:"created_at"`
	PublishedAt     time.Time `json:"published_at"`
	HTMLURL         string    `json:"html_url"`
}

type Config struct {
	Repo       string
	Token      string
	PerPage    int
	MaxPages   int
	TagFilter  string
	MinVersion string
	MaxVersion string
}

func main() {
	repo := flag.String("repo", "", "GitHub repository in format owner/repo (e.g., fluxcd/flux2)")
	token := flag.String("token", os.Getenv("GITHUB_TOKEN"), "GitHub personal access token (optional, can use GITHUB_TOKEN env var)")
	perPage := flag.Int("per-page", 30, "Number of releases per page (max 100)")
	maxPages := flag.Int("max-pages", 0, "Maximum number of pages to fetch (0 = all)")
	tagFilter := flag.String("tag-filter", "", "Filter releases by tag name regex pattern (e.g., '^prometheus-pushgateway-.*' or 'prometheus-pushgateway-.*')")
	minVersion := flag.String("min-version", "", "Minimum version to include (e.g., '3.5.0')")
	maxVersion := flag.String("max-version", "", "Maximum version to include (e.g., '3.6.0')")
	flag.Parse()

	if *repo == "" {
		fmt.Println("Error: repository is required")
		fmt.Println("\nUsage:")
		flag.PrintDefaults()
		fmt.Println("\nExample:")
		fmt.Println("  go run main.go -repo fluxcd/flux2")
		fmt.Println("  go run main.go -repo kubernetes/kubernetes -token YOUR_GITHUB_TOKEN")
		fmt.Println("  go run main.go -repo prometheus-community/helm-charts -tag-filter '^prometheus-pushgateway-.*'")
		fmt.Println("  go run main.go -repo fluxcd/flux2 -min-version '2.7.0' -max-version '2.7.5'")
		os.Exit(1)
	}

	config := Config{
		Repo:       *repo,
		Token:      *token,
		PerPage:    *perPage,
		MaxPages:   *maxPages,
		TagFilter:  *tagFilter,
		MinVersion: *minVersion,
		MaxVersion: *maxVersion,
	}

	releases, err := fetchReleases(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching releases: %v\n", err)
		os.Exit(1)
	}

	if config.TagFilter != "" {
		releases = filterReleases(releases, config.TagFilter)
	}

	if config.MinVersion != "" || config.MaxVersion != "" {
		releases = filterByVersion(releases, config.MinVersion, config.MaxVersion)
	}

	displayReleases(releases)
}

func fetchReleases(config Config) ([]Release, error) {
	var allReleases []Release
	page := 1

	for {
		if config.MaxPages > 0 && page > config.MaxPages {
			break
		}

		url := fmt.Sprintf("https://api.github.com/repos/%s/releases?per_page=%d&page=%d",
			config.Repo, config.PerPage, page)

		releases, hasMore, err := fetchReleasesPage(url, config.Token, config.PerPage)
		if err != nil {
			return nil, err
		}

		allReleases = append(allReleases, releases...)

		if !hasMore {
			break
		}

		page++
	}

	return allReleases, nil
}

func fetchReleasesPage(url, token string, perPage int) ([]Release, bool, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, false, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	if token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, false, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, false, fmt.Errorf("reading response: %w", err)
	}

	var releases []Release
	if err := json.Unmarshal(body, &releases); err != nil {
		return nil, false, fmt.Errorf("parsing JSON: %w", err)
	}

	hasMore := len(releases) == perPage

	return releases, hasMore, nil
}

func filterReleases(releases []Release, pattern string) []Release {
	re, err := regexp.Compile(pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid regex pattern: %v\n", err)
		return releases
	}

	var filtered []Release
	for _, release := range releases {
		if re.MatchString(release.TagName) {
			filtered = append(filtered, release)
		}
	}
	return filtered
}

func filterByVersion(releases []Release, minVer, maxVer string) []Release {
	var filtered []Release
	for _, release := range releases {
		version := extractVersion(release.TagName)
		if version == "" {
			continue
		}

		if minVer != "" && compareVersions(version, minVer) < 0 {
			continue
		}

		if maxVer != "" && compareVersions(version, maxVer) > 0 {
			continue
		}

		filtered = append(filtered, release)
	}
	return filtered
}

func extractVersion(tagName string) string {
	re := regexp.MustCompile(`v?(\d+\.\d+\.\d+)`)
	matches := re.FindStringSubmatch(tagName)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

func compareVersions(v1, v2 string) int {
	parts1 := parseVersion(v1)
	parts2 := parseVersion(v2)

	for i := 0; i < 3; i++ {
		if parts1[i] < parts2[i] {
			return -1
		}
		if parts1[i] > parts2[i] {
			return 1
		}
	}
	return 0
}

func parseVersion(version string) [3]int {
	var parts [3]int
	_, err := fmt.Sscanf(version, "%d.%d.%d", &parts[0], &parts[1], &parts[2])
	if err != nil {
		return [3]int{0, 0, 0}
	}
	return parts
}

func displayReleases(releases []Release) {
	if len(releases) == 0 {
		fmt.Println("No releases found")
		return
	}

	fmt.Printf("Found %d release(s)\n\n", len(releases))
	fmt.Println(strings.Repeat("=", 80))

	for i, release := range releases {
		fmt.Printf("\n[%d] %s", i+1, release.TagName)
		if release.Name != "" && release.Name != release.TagName {
			fmt.Printf(" - %s", release.Name)
		}
		fmt.Println()

		if release.Draft {
			fmt.Println("Status: DRAFT")
		}
		if release.Prerelease {
			fmt.Println("Status: PRERELEASE")
		}

		fmt.Printf("Published: %s\n", release.PublishedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("URL: %s\n", release.HTMLURL)

		if release.Body != "" {
			fmt.Println("\nRelease Notes:")
			fmt.Println(strings.Repeat("-", 80))
			fmt.Println(release.Body)
		}

		fmt.Println(strings.Repeat("=", 80))
	}
}
