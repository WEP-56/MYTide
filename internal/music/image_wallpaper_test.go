package music

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestWallpaperArtworkFetchesSourceWithoutCachingRestrictedBytes(t *testing.T) {
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 2100, 1200))); err != nil {
		t.Fatal(err)
	}
	var got chan string
	got = make(chan string, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.URL.RequestURI()
		switch r.URL.Path {
		case "/private":
			w.Header().Set("Cache-Control", "private")
		case "/no-store":
			w.Header().Set("Cache-Control", "no-store")
		case "/vary":
			w.Header().Set("Vary", "*")
		}
		_, _ = io.Copy(w, bytes.NewReader(img.Bytes()))
	}))
	defer server.Close()
	images, headers := Images, ImageHeaders
	t.Cleanup(func() { Images, ImageHeaders = images, headers })
	Images = NewImageCache(t.TempDir(), int64(10<<20))
	ImageHeaders = nil
	raw := "/picture?opaque=AB%2F99&width=600"
	res, err := RequestImage(server.URL+raw, 4096).LoadWallpaper(context.Background())
	if err != nil || !bytes.Equal(res.Data, img.Bytes()) || <-got != raw {
		t.Fatalf("original source lost: %v", err)
	}
	r := RequestImage(server.URL+"/picture?width={size}", 2400)
	if _, err := r.LoadWallpaper(context.Background()); err != nil || <-got != "/picture?width=2400" {
		t.Fatalf("declared template lost: %v", err)
	}
	for _, path := range []string{"/private", "/no-store", "/vary"} {
		res, err := RequestImage(server.URL+path, 1920).LoadWallpaper(context.Background())
		if err == nil || len(res.Data) != 0 || <-got != path {
			t.Fatalf("persistable private picture %s: %v", path, err)
		}
	}
	ImageHeaders = func(*url.URL) map[string]string { return map[string]string{"Cookie": "test-account"} }
	res, err = RequestImage(server.URL+"/auth", 1920).LoadWallpaper(context.Background())
	if err == nil || len(res.Data) != 0 || len(got) != 0 || len(Images.entries) != 0 {
		t.Fatal("authenticated imagery fetched or wallpaper bytes entered the image cache")
	}
}

func TestWallpaperArtworkReusesOnlyFreshExactPublicCache(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 600, 500))); err != nil {
		t.Fatal(err)
	}
	hits := make(chan string, 5)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits <- r.URL.Path
		if r.URL.Path == "/restricted" {
			w.Header().Set("Cache-Control", "private")
		}
		_, _ = w.Write(encoded.Bytes())
	}))
	defer server.Close()
	savedImages, savedHeaders := Images, ImageHeaders
	t.Cleanup(func() { Images, ImageHeaders = savedImages, savedHeaders })
	Images = NewImageCache(t.TempDir(), int64(2<<20))
	ImageHeaders = nil
	for _, path := range []string{"/art.jpg", "/600/resize.jpg", "/restricted"} {
		if _, err := RequestImage(server.URL+path, 600).Load(); err != nil {
			t.Fatal(err)
		}
		<-hits
	}
	// Opaque URLs keep the same network identity independent of display size.
	if _, err := RequestImage(server.URL+"/art.jpg", 2400).LoadWallpaper(context.Background()); err != nil || len(hits) > 0 {
		t.Fatalf("public exact hit re-requested: %v", err)
	}
	if _, err := RequestImage(server.URL+"/{size}/resize.jpg", 2400).LoadWallpaper(context.Background()); err != nil || <-hits != "/2400/resize.jpg" {
		t.Fatalf("render used a smaller nonexact version: %v", err)
	}
	if res, err := RequestImage(server.URL+"/restricted", 2400).LoadWallpaper(context.Background()); err == nil || len(res.Data) != 0 || <-hits != "/restricted" {
		t.Fatal("private cached image was treated as public")
	}
}
