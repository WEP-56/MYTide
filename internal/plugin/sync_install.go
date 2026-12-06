package plugin

import (
	"context"
	"errors"
	"net/url"
	"runtime"
)

// FetchVersion resolves the recorded release tag, never the latest release.
// A commit origin is downloaded by that exact recorded commit instead.
func FetchVersion(ctx context.Context, repo, version, dir string) (*Pending, error) {
	canonical, err := ParseRepo(repo)
	if err != nil {
		return nil, err
	}
	if version == "" || len(version) > 200 {
		return nil, errors.New("missing plugin version")
	}
	if hostPlatform == "android" {
		if _, err := RepositoryCompatibility(ctx, canonical, version, hostPlatform); err != nil {
			return nil, err
		}
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Zip    string `json:"zipball_url"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
			API  string `json:"url"`
		} `json:"assets"`
	}
	status, err := githubGetContext(ctx, "/repos/"+canonical+"/releases/tags/"+url.PathEscape(version), &rel)
	if err != nil {
		return nil, err
	}
	archive := ""
	if status == 200 {
		if rel.Tag != version {
			return nil, errors.New("release version mismatch")
		}
		archive = rel.Zip
		names := make([]string, len(rel.Assets))
		for i, a := range rel.Assets {
			names[i] = a.Name
		}
		if at := pickAsset(names, hostPlatform, runtime.GOARCH); at >= 0 {
			archive = rel.Assets[at].URL
			if withToken() && rel.Assets[at].API != "" {
				archive = rel.Assets[at].API
			}
		} else if onlyOtherPlatformAssets(names, hostPlatform, runtime.GOARCH) {
			return nil, &UnsupportedPlatform{hostPlatform, "release only contains packages for other platforms"}
		}
	} else {
		// Only immutable commit IDs may bypass release lookup, not arbitrary branches.
		if len(version) < 12 || len(version) > 40 {
			return nil, errors.New("recorded plugin release is unavailable")
		}
		for _, c := range version {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
				return nil, errors.New("recorded plugin release is unavailable")
			}
		}
		archive = githubAPI + "/repos/" + canonical + "/zipball/" + version
	}
	return FetchRelease(&Release{Repo: canonical, Version: version, url: archive, ctx: ctx}, dir)
}
