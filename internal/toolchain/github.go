package toolchain

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ReleaseAsset is one downloadable asset of a release.
type ReleaseAsset struct {
	Name   string
	URL    string
	Digest string
	Size   int64
}

// Release is the subset of GitHub release metadata we use.
type Release struct {
	Tag    string
	Assets []ReleaseAsset
}

// ReleaseSource is the boundary around GitHub releases (fakeable in tests).
type ReleaseSource interface {
	Latest(ctx context.Context, repo string) (Release, error)
	ByTag(ctx context.Context, repo, tag string) (Release, error)
}

// GitHubReleases reads GitHub's public release API.
type GitHubReleases struct {
	Client  *http.Client
	BaseURL string
}

func NewGitHubReleases(client *http.Client) *GitHubReleases {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &GitHubReleases{Client: client, BaseURL: "https://api.github.com"}
}

func (g *GitHubReleases) Latest(ctx context.Context, repo string) (Release, error) {
	return g.fetch(ctx, g.BaseURL+"/repos/"+repo+"/releases/latest")
}

func (g *GitHubReleases) ByTag(ctx context.Context, repo, tag string) (Release, error) {
	return g.fetch(ctx, g.BaseURL+"/repos/"+repo+"/releases/tags/"+url.PathEscape(tag))
}

func (g *GitHubReleases) fetch(ctx context.Context, endpoint string) (Release, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Release{}, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "Audiofonyx")

	response, err := g.Client.Do(request)
	if err != nil {
		return Release{}, fmt.Errorf("release request: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return Release{}, fmt.Errorf("read release response: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		if response.StatusCode == http.StatusNotFound {
			return Release{}, ErrVersionNotFound
		}
		message := strings.TrimSpace(string(body))
		if len(message) > 300 {
			message = message[:300]
		}
		return Release{}, fmt.Errorf("release API status %d: %s", response.StatusCode, message)
	}

	var parsed struct {
		TagName string `json:"tag_name"`
		Assets  []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
			Digest             string `json:"digest"`
			Size               int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Release{}, fmt.Errorf("decode release: %w", err)
	}
	release := Release{Tag: parsed.TagName}
	for _, asset := range parsed.Assets {
		release.Assets = append(release.Assets, ReleaseAsset{
			Name: asset.Name, URL: asset.BrowserDownloadURL, Digest: asset.Digest, Size: asset.Size,
		})
	}
	if release.Tag == "" {
		return Release{}, errors.New("release API returned no tag")
	}
	return release, nil
}
