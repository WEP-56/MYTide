package plugin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAndroidCompatibility(t *testing.T) {
	for _, tc := range []struct {
		m        Manifest
		platform string
		blocked  bool
	}{
		{Manifest{}, "android", false},
		{Manifest{Permissions: Permissions{Process: Programs{"ffmpeg"}}}, "android", true},
		{Manifest{Permissions: Permissions{Process: Programs{"ffmpeg"}}}, "windows", false},
		{Manifest{Platforms: []string{"windows", "macos"}}, "android", true},
		{Manifest{Platforms: []string{"macos"}}, "darwin", false},
		{Manifest{Platforms: []string{"android"}}, "android", false},
	} {
		err := CheckCompatibility(tc.m, tc.platform)
		if (err != nil) != tc.blocked {
			t.Fatalf("%s %+v: %v", tc.platform, tc.m, err)
		}
	}
	if got := pickAsset([]string{"plugin-android-arm64.zip", "plugin-windows-amd64.zip"}, "darwin", "arm64"); got != -1 {
		t.Fatal("Android asset treated as universal")
	}
	if got := pickAsset([]string{"plugin-windows-amd64.zip", "plugin-android-arm64.zip"}, "android", "arm64"); got != 1 {
		t.Fatal("Android asset not selected")
	}
}

func TestCompatibilityPreflightCachesWithoutArchive(t *testing.T) {
	oldAPI, oldClient := githubAPI, installClient
	defer func() { githubAPI, installClient = oldAPI, oldClient; SetCompatibilityCacheDir("") }()
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/repos/owner/desktop/contents/plugin.json" {
			t.Errorf("downloaded unexpected resource %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]string{"encoding": "base64", "content": base64.StdEncoding.EncodeToString([]byte(`{"id":"desktop","permissions":{"process":["ffmpeg"]}}`))})
	}))
	defer server.Close()
	githubAPI = server.URL
	installClient = server.Client()
	dir := t.TempDir()
	SetCompatibilityCacheDir(dir)
	for range 2 {
		known, err := RepositoryCompatibility(context.Background(), "owner/desktop", "v1", "android")
		var blocked *UnsupportedPlatform
		if !known || !errors.As(err, &blocked) {
			t.Fatal(known, err)
		}
	}
	SetCompatibilityCacheDir(dir) // fresh process reads the persisted manifest
	known, err := RepositoryCompatibility(context.Background(), "owner/desktop", "v1", "android")
	if !known || err == nil || calls != 1 {
		t.Fatal("repeated incompatible archive requests", calls, err)
	}
}
