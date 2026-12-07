package plugin

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

var hostPlatform = runtime.GOOS

func SetHostPlatform(platform string) { hostPlatform = platform }
func HostPlatform() string            { return hostPlatform }

type UnsupportedPlatform struct{ Platform, Reason string }

func (p *Plugin) Platforms() []string { return append([]string(nil), p.manifest.Platforms...) }

func (e *UnsupportedPlatform) Error() string {
	return fmt.Sprintf("not compatible with %s: %s", e.Platform, e.Reason)
}
func CheckCompatibility(m Manifest, platform string) error {
	if platform == "android" {
		if err := checkAndroid(m); err != nil {
			return err
		}
	}
	if len(m.Platforms) > 0 {
		found := false
		for _, p := range m.Platforms {
			p = strings.ToLower(p)
			if p == "macos" {
				p = "darwin"
			}
			if p == platform || p == "*" {
				found = true
			}
		}
		if !found {
			return &UnsupportedPlatform{platform, "plugin does not declare support for this platform"}
		}
	}
	// Permissions describe capabilities, not mandatory dependencies. For example,
	// Bilibili streams AAC-LC directly and only uses ffmpeg for HE-AAC. Android
	// denies spawn at the call site instead of rejecting the whole plugin.
	return nil
}
func onlyOtherPlatformAssets(names []string, platform, arch string) bool {
	if pickAsset(names, platform, arch) >= 0 {
		return false
	}
	for _, name := range names {
		if strings.HasSuffix(strings.ToLower(name), ".zip") {
			return true
		}
	}
	return false
}

type compatibilityRecord struct {
	At       time.Time
	Manifest Manifest
}

var compatibilityCache struct {
	sync.Mutex
	dir     string
	entries map[string]compatibilityRecord
}

func SetCompatibilityCacheDir(dir string) {
	compatibilityCache.Lock()
	defer compatibilityCache.Unlock()
	compatibilityCache.dir = dir
	compatibilityCache.entries = map[string]compatibilityRecord{}
}

// Inspect before downloading. Missing metadata remains unknown, not verified.
func RepositoryCompatibility(ctx context.Context, repo, ref, platform string) (bool, error) {
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(repo+"\x00"+ref)))
	compatibilityCache.Lock()
	dir := compatibilityCache.dir
	record, ok := compatibilityCache.entries[key]
	if !ok && dir != "" {
		b, err := os.ReadFile(filepath.Join(dir, key+".json"))
		if err == nil && json.Unmarshal(b, &record) == nil {
			ok = true
		}
	}
	compatibilityCache.Unlock()
	if ok && time.Since(record.At) < 24*time.Hour {
		return true, CheckCompatibility(record.Manifest, platform)
	}
	var answer struct {
		Content  string
		Encoding string
	}
	path := "/repos/" + repo + "/contents/plugin.json"
	if ref != "" {
		path += "?ref=" + url.QueryEscape(ref)
	}
	status, err := githubGetContext(ctx, path, &answer)
	if err != nil {
		return false, err
	}
	if status != 200 || answer.Encoding != "base64" {
		return false, nil
	}
	b, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(answer.Content, "\n", ""))
	if err != nil || len(b) > 1<<20 {
		return false, nil
	}
	var m Manifest
	if json.Unmarshal(b, &m) != nil || m.ID == "" {
		return false, nil
	}
	record = compatibilityRecord{time.Now(), m}
	compatibilityCache.Lock()
	if compatibilityCache.entries == nil {
		compatibilityCache.entries = map[string]compatibilityRecord{}
	}
	compatibilityCache.entries[key] = record
	if dir != "" {
		if b, err := json.Marshal(record); err == nil {
			os.MkdirAll(dir, 0700)
			os.WriteFile(filepath.Join(dir, key+".json"), b, 0600)
		}
	}
	compatibilityCache.Unlock()
	return true, CheckCompatibility(m, platform)
}
