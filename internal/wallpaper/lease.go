// Package wallpaper coordinates temporary ownership of a single Windows
// desktop picture. The Windows API, and only that API, changes the picture.
package wallpaper

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrUnsupported    = errors.New("need a static picture and fill, fit, or stretch")
	ErrChanged        = errors.New("desktop settings changed outside MYTide")
	ErrRestore        = errors.New("desktop recovery pending")
	ErrNotReady       = errors.New("Windows desktop is not ready")
	ErrDetached       = errors.New("recorded desktop monitor is disconnected")
	ErrPrimaryChanged = errors.New("primary desktop monitor changed")
)

// Position uses DESKTOP_WALLPAPER_POSITION. We never set this global preference.
type Picture struct {
	Device   string
	Path     string
	Position uint32
	Dynamic  bool
}

type Desktop interface {
	// Read("") resolves the current primary. Read(device) must not silently
	// substitute another monitor if this one has been disconnected.
	Read(device string) (Picture, error)
	Set(device, path string) error
}

type journal struct {
	Original Picture
	Token    string
	Slot     int  // the last requested generated image, never a path supplied by the journal
	InFlight bool // a crash can leave either side of SetWallpaper visible
}

// A fresh pair of file names per lease keeps disk usage bounded and makes
// both sides of an interrupted SetWallpaper recoverable without overwriting
// the image Windows is displaying.
type Lease struct {
	journal
	dir     string
	current string
}

const record = "restore.json"

func same(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func (p Picture) supported() bool {
	return !p.Dynamic && p.Device != "" && p.Position >= 2 && p.Position <= 4 &&
		filepath.IsAbs(p.Path) && !strings.HasPrefix(p.Path, "\\\\") && !strings.HasPrefix(p.Path, "//")
}

func (p Picture) available() bool {
	if !p.supported() {
		return false
	}
	fi, err := os.Stat(p.Path)
	return err == nil && fi.Mode().IsRegular() && fi.Size() > 0
}

// Begin is called only for an enabled feature. No system settings are
// changed until a complete wallpaper has been rendered.
func Begin(dir string, desk Desktop) (*Lease, error) {
	if err := retire(dir, desk); err != nil {
		return nil, err
	}
	p, err := desk.Read("")
	if err != nil {
		return nil, err
	}
	// Restore this exact monitor's parked lease before any new snapshot.
	// Missing/changed originals never become the next session's original.
	name := parkedName(p.Device)
	if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
		if err := recoverPicture(dir, name, desk); err != nil {
			return nil, err
		}
		old := p.Device
		p, err = desk.Read("")
		if err != nil {
			return nil, err
		}
		if p.Device != old {
			return nil, ErrPrimaryChanged
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	// The shell can copy the old primary's picture to a newly active
	// display. An app-owned slot is not a recoverable original for it.
	if same(filepath.Dir(p.Path), dir) && strings.HasPrefix(filepath.Base(p.Path), "tide-") {
		return nil, ErrRestore
	}
	if !p.available() {
		return nil, ErrUnsupported
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	// Interrupted prepared frames are never live paths; only published slots
	// have a lease token. Do not accumulate them between opt-in sessions.
	if entries, err := os.ReadDir(dir); err == nil {
		for _, ent := range entries {
			name := ent.Name()
			if ent.Type().IsRegular() && strings.HasPrefix(name, "frame-") && strings.HasSuffix(name, ".tmp") {
				_ = os.Remove(filepath.Join(dir, name))
			}
		}
	}
	var key [16]byte
	rand.Read(key[:])
	return &Lease{journal: journal{Original: p, Token: hex.EncodeToString(key[:])}, dir: dir, current: p.Path}, nil
}

func (l *Lease) slot(n int) string {
	return filepath.Join(l.dir, fmt.Sprintf("tide-%s-%d.png", l.Token, n))
}

// save never leaves a partial journal at the recovery path. The app already
// holds its single-instance lock. Persist both intent and completion so
// selecting an older image in Windows Settings is treated as an override.
func (l *Lease) save() error {
	f, err := os.CreateTemp(l.dir, "restore-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(l.journal)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(l.dir, record))
}

// Stage writes a complete opaque PNG off the UI thread. It does not touch
// any live frame, recovery state or Windows settings. Caller removes the
// temporary file if a queued frame is cancelled, superseded or rejected.
func (l *Lease) Stage(frame *image.RGBA) (string, error) {
	return l.StageContext(context.Background(), frame)
}

type wallpaperContextWriter struct {
	context.Context
	io.Writer
}

func (w wallpaperContextWriter) Write(b []byte) (int, error) {
	if err := w.Err(); err != nil {
		return 0, err
	}
	return w.Writer.Write(b)
}

func (l *Lease) StageContext(ctx context.Context, frame *image.RGBA) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if frame == nil || frame.Bounds().Empty() {
		return "", errors.New("empty wallpaper")
	}
	f, err := os.CreateTemp(l.dir, "frame-*.tmp")
	if err != nil {
		return "", err
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	err = enc.Encode(wallpaperContextWriter{ctx, f}, frame)
	if err == nil {
		err = ctx.Err()
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func (l *Lease) Check(desk Desktop) error {
	p, err := desk.Read("")
	if err != nil {
		return err
	}
	if p.Device != l.Original.Device {
		return ErrPrimaryChanged
	}
	if p.Position != l.Original.Position || p.Dynamic || !same(p.Path, l.current) {
		return ErrChanged
	}
	return nil
}

// Apply and Recover are serialized on MyGo's STA. Do not mutate the user's
// desktop unless it still matches the last observed state *after* encoding.
func (l *Lease) Apply(desk Desktop, staged string) error {
	if !same(filepath.Dir(staged), l.dir) || !strings.HasPrefix(filepath.Base(staged), "frame-") || filepath.Ext(staged) != ".tmp" {
		return errors.New("not a staged wallpaper")
	}
	if err := l.Check(desk); err != nil {
		return err
	}
	if same(l.current, l.Original.Path) && !l.Original.available() {
		return ErrUnsupported
	}
	l.Slot = 0
	if same(l.current, l.slot(0)) {
		l.Slot = 1
	}
	next := l.slot(l.Slot)
	l.InFlight = true
	if err := l.save(); err != nil {
		return err
	}
	if err := os.Rename(staged, next); err != nil {
		return err
	}
	if err := l.Check(desk); err != nil {
		return err
	}
	if err := desk.Set(l.Original.Device, next); err != nil {
		return err
	}
	l.current = next
	if err := l.Check(desk); err != nil {
		return err
	}
	l.InFlight = false
	return l.save()
}

// Park only a verified disconnected monitor's receipt. This keeps the original
// and both generated slot files intact while a different monitor is primary.
// One atomic rename, no deletion of an existing receipt.
func retire(dir string, desk Desktop) error {
	if err := recoverPicture(dir, record, desk); err != nil {
		if !errors.Is(err, ErrDetached) {
			return err
		}
		l, err := readRecord(dir, record)
		if err != nil || l == nil {
			return ErrRestore
		}
		dst := filepath.Join(dir, parkedName(l.Original.Device))
		if _, err := os.Lstat(dst); !errors.Is(err, os.ErrNotExist) {
			return ErrRestore
		}
		if err := os.Rename(filepath.Join(dir, record), dst); err != nil {
			return fmt.Errorf("%w: %w", ErrRestore, err)
		}
	}
	return nil
}

const parkedPrefix = "detached-"

func parkedName(device string) string {
	return fmt.Sprintf("%s%x.json", parkedPrefix, sha256.Sum256([]byte(device)))
}

func readRecord(dir, name string) (*Lease, error) {
	path := filepath.Join(dir, name)
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRestore, err)
	}
	l := &Lease{dir: dir}
	if json.Unmarshal(b, &l.journal) != nil || !l.Original.supported() || len(l.Token) != 32 || l.Slot < 0 || l.Slot > 1 {
		return nil, ErrRestore
	}
	if _, err := hex.DecodeString(l.Token); err != nil {
		return nil, ErrRestore
	}
	if name != record && name != parkedName(l.Original.Device) {
		return nil, ErrRestore
	}
	return l, nil
}

// Recover restores the active picture and any connected formerly detached
// display. A parked monitor needs no write until its exact ID returns.
func Recover(dir string, desk Desktop) error {
	return errors.Join(retire(dir, desk), RecoverParked(dir, desk))
}

// RecoverParked can also run while an unrelated monitor's lease is live.
func RecoverParked(dir string, desk Desktop) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%w: %v", ErrRestore, err)
	}
	var recovery error
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, parkedPrefix) || len(name) != len(parkedPrefix)+64+len(".json") || !strings.HasSuffix(name, ".json") {
			continue
		}
		err := recoverPicture(dir, name, desk)
		if !errors.Is(err, ErrDetached) && !errors.Is(err, ErrChanged) {
			recovery = errors.Join(recovery, err)
		}
	}
	return recovery
}

// Only exact current-slot ownership at the original position/mode permits
// restore. A different picture or dynamic mode is the user's to keep.
func recoverPicture(dir, name string, desk Desktop) error {
	l, err := readRecord(dir, name)
	if l == nil {
		return err
	}
	p, err := desk.Read(l.Original.Device)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRestore, err)
	}
	if p.Device != l.Original.Device {
		return ErrRestore
	}
	owned := same(p.Path, l.slot(l.Slot)) || l.InFlight && same(p.Path, l.slot(1-l.Slot))
	untouched := l.InFlight && same(p.Path, l.Original.Path)
	changed := p.Dynamic || p.Position != l.Original.Position || (!owned && !untouched)
	if owned && !changed {
		if !l.Original.available() {
			return ErrRestore
		}
		if err := desk.Set(p.Device, l.Original.Path); err != nil {
			return fmt.Errorf("%w: %w", ErrRestore, err)
		}
		after, err := desk.Read(p.Device)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrRestore, err)
		}
		if after.Device != p.Device || !same(after.Path, l.Original.Path) {
			return ErrRestore
		}
		p = after
	}
	if err := os.Remove(filepath.Join(dir, name)); err != nil {
		return ErrRestore
	}
	for i := 0; i < 2; i++ {
		if !same(p.Path, l.slot(i)) {
			os.Remove(l.slot(i))
		}
	}
	if changed {
		return ErrChanged
	}
	return nil
}
