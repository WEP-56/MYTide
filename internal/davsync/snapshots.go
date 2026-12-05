package davsync

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

const legacyFile = "mytide-sync-v1.json"
const maxSnapshots = 256
const maxListing = 2 << 20

var errMissingFolder = errors.New("WebDAV folder does not exist")

var snapshotName = regexp.MustCompile(`^mytide-sync-v1-[0-9a-f]{32}-[0-9a-f]{32}\.json$`)
var deviceName = regexp.MustCompile(`^[0-9a-f]{32}$`)

type SnapshotSet struct {
	Document Document
	Files    []string
}

// list recognizes MYTide files immediately inside the configured folder. It
// does not recurse into other folders or follow server-supplied URLs.
//
// What a server may vary without breaking this:
//
//   - href may be absolute (http://host/dav/x) or path-only (/dav/x), and may
//     or may not end the collection with a slash. It is resolved against base.
//   - resourcetype may be empty, self-closed or hold <collection/>; only the
//     name decides what is a snapshot.
//   - propstat may split into one 200 and one 404 block, as Cloudreve and
//     Nextcloud do when a requested property is missing. A 404 for a property
//     is not a 404 for the resource.
//   - Extra files and folders in the same directory are ignored.
//
// A response whose first status line is not 2xx for one of our own files is
// an error: the server says it cannot serve it, and reading on would risk
// merging a stale set.
func (c *Client) list(ctx context.Context) ([]string, error) {
	r, err := c.request(ctx, "PROPFIND", "", []byte(`<?xml version="1.0" encoding="utf-8"?><d:propfind xmlns:d="DAV:"><d:prop><d:resourcetype/></d:prop></d:propfind>`), "")
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode == 404 {
		return nil, errMissingFolder
	}
	if r.StatusCode != 207 {
		return nil, statusError(r, "PROPFIND", "list folder")
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, maxListing+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxListing {
		return nil, errors.New("WebDAV folder listing is too large")
	}
	var listing struct {
		XMLName   xml.Name `xml:"DAV: multistatus"`
		Responses []struct {
			Href   string `xml:"DAV: href"`
			Status string `xml:"DAV: status"`
		} `xml:"DAV: response"`
	}
	if err := xml.Unmarshal(b, &listing); err != nil {
		return nil, errors.New("WebDAV returned an invalid folder listing")
	}
	var files []string
	for _, item := range listing.Responses {
		u, err := url.Parse(item.Href)
		if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			continue
		}
		absolute := c.base.ResolveReference(u)
		if !strings.EqualFold(absolute.Host, c.base.Host) || absolute.Scheme != c.base.Scheme {
			continue
		}
		name, ok := strings.CutPrefix(absolute.Path, c.base.Path)
		if ok && (name == "" || name == legacyFile || snapshotName.MatchString(name)) && item.Status != "" {
			fields := strings.Fields(item.Status)
			if len(fields) < 2 || len(fields[1]) != 3 || fields[1][0] != '2' {
				return nil, errors.New("WebDAV reported an inaccessible resource in the folder listing")
			}
		}
		if !ok || (name != legacyFile && !snapshotName.MatchString(name)) {
			continue
		}
		if !slices.Contains(files, name) {
			files = append(files, name)
		}
		if len(files) > maxSnapshots {
			return nil, errors.New("too many MYTide sync snapshots")
		}
	}
	slices.Sort(files)
	return files, nil
}

func (c *Client) readFile(ctx context.Context, name string) ([]byte, error) {
	r, err := c.request(ctx, "GET", name, nil, "")
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode == 404 {
		return nil, ErrConflict
	} // another device compacted; retry from a fresh listing
	if r.StatusCode != 200 {
		return nil, statusError(r, "GET", "read file")
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, MaxSize+1))
	if len(b) > MaxSize {
		return nil, errors.New("sync file is too large")
	}
	return b, err
}

// ReadSnapshots merges immutable device snapshots. Older clients' single file
// remains readable but is never overwritten or deleted by this protocol.
//
// The folder is listed first and created only if the listing says 404. Servers
// that answer MKCOL on an existing folder with 405 are accepted, as that is
// the common way of saying "already there"; after creating, the listing runs
// again regardless, so a competing client that created it first is harmless.
//
// A wrong password surfaces here as a decryption failure on the first file,
// not as an HTTP error: the server accepts the credentials, but the file
// cannot be opened. Nothing is uploaded in that case.
func (c *Client) ReadSnapshots(ctx context.Context, password string) (SnapshotSet, error) {
	set := SnapshotSet{Document: Document{Version: 1}}
	files, err := c.list(ctx)
	if errors.Is(err, errMissingFolder) && c.base.Path != "/" {
		r, createErr := c.request(ctx, "MKCOL", "", nil, "")
		if createErr != nil {
			return set, createErr
		}
		r.Body.Close()
		// A competing client may already have created the folder. Always re-list it.
		if r.StatusCode != 201 && r.StatusCode != 405 {
			return set, statusError(r, "MKCOL", "create folder")
		}
		files, err = c.list(ctx)
	}
	if err != nil {
		return set, err
	}
	var total int
	for _, name := range files {
		b, err := c.readFile(ctx, name)
		if err != nil {
			return set, err
		}
		total += len(b)
		if total > 16*MaxSize {
			return set, errors.New("sync snapshots are too large")
		}
		d, err := Open(b, password)
		if err != nil {
			return set, err
		}
		set.Document, err = Merge(set.Document, d)
		if err != nil {
			return set, err
		}
	}
	set.Files = files
	return set, nil
}

// WriteSnapshot never overwrites another file. A fresh random name allows
// simultaneous writers even on servers that ignore HTTP conditional headers.
// Only older snapshots from this device, included in the caller's merge, are
// removed, and only after the new encrypted bytes have been read back intact.
func (c *Client) WriteSnapshot(ctx context.Context, device string, b []byte, previous []string) (string, error) {
	if !deviceName.MatchString(device) || len(b) > MaxSize {
		return "", errors.New("invalid sync snapshot")
	}
	name := "mytide-sync-v1-" + device + "-" + NewEvent() + ".json"
	// Partial uploads must never be discovered as snapshots by another device.
	stage := name + ".part"
	r, err := c.request(ctx, "PUT", stage, b, "")
	if err != nil {
		return "", err
	}
	r.Body.Close()
	if r.StatusCode != 200 && r.StatusCode != 201 && r.StatusCode != 204 {
		return "", statusError(r, "PUT", "upload file")
	}
	published := false
	defer func() {
		if !published {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if r, err := c.request(cleanup, "DELETE", stage, nil, ""); err == nil {
				r.Body.Close()
			}
		}
	}()
	stored, err := c.readFile(ctx, stage)
	if err != nil {
		return "", err
	}
	if !bytes.Equal(stored, b) {
		return "", errors.New("WebDAV did not retain the complete sync file")
	}
	r, err = c.request(ctx, "MOVE", stage, nil, name)
	if err != nil {
		return "", err
	}
	r.Body.Close()
	// The target is a fresh random name, so 409 (Nutstore) or 412 (RFC) here
	// means the server is confused, not that another device won a race; the
	// staged file is removed below and the next sync starts over.
	if r.StatusCode != 201 && r.StatusCode != 204 {
		return "", statusError(r, "MOVE", "publish snapshot")
	}
	published = true
	for _, old := range previous {
		if !snapshotName.MatchString(old) || !strings.HasPrefix(old, "mytide-sync-v1-"+device+"-") || old == name {
			continue
		}
		// Failed cleanup leaves an older valid snapshot; it cannot erase a newer
		// account revision and can be cleaned up during the next changed sync.
		r, err := c.request(ctx, "DELETE", old, nil, "")
		if err == nil {
			r.Body.Close()
		}
	}
	return name, nil
}
