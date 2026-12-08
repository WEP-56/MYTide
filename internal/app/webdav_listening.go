package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"mygo-music/internal/davsync"
	"mygo-music/internal/local"
	"mygo-music/internal/player"
)

type listeningContent struct {
	Source  string          `json:"source,omitempty"`
	Session *player.Session `json:"session,omitempty"`
}
type listeningHistory struct {
	Observed string             `json:"observed"`
	Local    *davsync.Listening `json:"local,omitempty"`
	Latest   *davsync.Listening `json:"latest,omitempty"`
}

var listeningPath = func(c webDAVConfig) string {
	key := davsync.Digest([]string{c.URL, c.Username, c.Device})
	return userDataDir("sync-listening-" + key + ".json")
}

func (a *app) listeningContent() listeningContent {
	result := listeningContent{Source: a.settings.Source}
	if a.library != nil {
		result.Source = a.library.id
	}
	if s, ok := a.pl.Session(); ok {
		// Local file IDs have meaning on this device only. Do not export filesystem
		// paths, signed image URLs or share links as part of a playback bookmark.
		clean := s
		clean.Queue = nil
		clean.Order = nil
		mapping := map[int]int{}
		for i, tr := range s.Queue {
			selected := -1
			if s.At >= 0 && s.At < len(s.Order) {
				selected = s.Order[s.At]
			}
			if len(clean.Queue) >= 1999 && i != selected {
				continue
			}
			if tr.Source == local.ID || tr.Source == "" || a.libOf(tr.Source) == nil {
				continue
			}
			tr.URL, tr.Description, tr.Album.ImageURL = "", "", ""
			tr.Artists = slices.Clone(tr.Artists)
			tr.Album.Artists = slices.Clone(tr.Album.Artists)
			for j := range tr.Artists {
				tr.Artists[j].ImageURL = ""
			}
			for j := range tr.Album.Artists {
				tr.Album.Artists[j].ImageURL = ""
			}
			mapping[i] = len(clean.Queue)
			clean.Queue = append(clean.Queue, tr)
		}
		selected := -1
		if s.At >= 0 && s.At < len(s.Order) {
			selected = s.Order[s.At]
		}
		clean.At = -1
		for _, old := range s.Order {
			if at, ok := mapping[old]; ok {
				if old == selected {
					clean.At = len(clean.Order)
				}
				clean.Order = append(clean.Order, at)
			}
		}
		if len(clean.Queue) > 0 && clean.At >= 0 {
			clean.Position = max(0, clean.Position/1000*1000)
			result.Session = &clean
		}
	}
	return result
}

func decodeListening(l *davsync.Listening) (listeningContent, error) {
	if l == nil {
		return listeningContent{}, nil
	}
	content := listeningContent{Source: l.Source}
	if len(l.Session) == 0 {
		return content, nil
	}
	var s player.Session
	if json.Unmarshal(l.Session, &s) != nil || len(s.Queue) == 0 || len(s.Queue) > 2000 || len(s.Order) != len(s.Queue) || s.At < 0 || s.At >= len(s.Order) || s.Position < 0 || s.Position > int64(365*24*time.Hour/time.Millisecond) || s.Repeat > player.RepeatOne {
		return content, errors.New("invalid synchronized playback queue")
	}
	seen := map[int]bool{}
	for _, at := range s.Order {
		if at < 0 || at >= len(s.Queue) || seen[at] {
			return content, errors.New("invalid synchronized queue order")
		}
		seen[at] = true
	}
	for _, tr := range s.Queue {
		if tr.ID == "" || tr.Source == "" || tr.Source == local.ID {
			return content, errors.New("invalid synchronized track source")
		}
	}
	content.Session = &s
	return content, nil
}

func (a *app) prepareListening(plan *syncPlan, config webDAVConfig) error {
	if config.PluginOnly {
		return nil
	}
	plan.listeningFile = listeningPath(config)
	b, err := os.ReadFile(plan.listeningFile)
	if err == nil {
		if json.Unmarshal(b, &plan.listeningHistory) != nil {
			return errors.New("could not read local playback sync state")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := decodeListening(plan.remote.Listening); err != nil {
		return err
	}
	if err := a.onSyncUI(plan.ctx, func() error { plan.listeningBefore = a.listeningContent(); return nil }); err != nil {
		return err
	}
	h := &plan.listeningHistory
	current := davsync.Digest(plan.listeningBefore)
	if h.Observed == "" {
		h.Observed = current
		// A newly connected device first offers the remote bookmark for restore.
		// Existing local state is published only when the cloud has no bookmark.
		if plan.remote.Listening == nil && (plan.listeningBefore.Session != nil || plan.listeningBefore.Source != "") {
			h.Observed = ""
		}
	}
	if current != h.Observed {
		generation := uint64(1)
		for _, old := range []*davsync.Listening{h.Local, h.Latest, plan.remote.Listening} {
			if old != nil {
				generation = max(generation, old.Generation+1)
			}
		}
		session, _ := json.Marshal(plan.listeningBefore.Session)
		if len(session) > 1<<20 {
			plan.issues = append(plan.issues, T("Playback queue is too large to sync; plugins and sign-ins still sync"))
			return nil
		}
		if plan.listeningBefore.Session == nil {
			session = nil
		}
		h.Local = &davsync.Listening{Generation: generation, Event: davsync.NewEvent(), Source: plan.listeningBefore.Source, Session: session}
		h.Observed = current
	}
	if davsync.NewerListening(plan.remote.Listening, h.Latest) {
		h.Latest = plan.remote.Listening
	}
	plan.local.Listening = h.Local
	if h.Local != nil {
		plan.local.Version = 2
	}
	return nil
}

func saveListeningHistory(path string, h listeningHistory) error {
	if path == "" {
		return nil
	}
	b, err := json.Marshal(h)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "listening-*.part")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func (a *app) finishListening(plan *syncPlan) {
	if plan.listeningFile == "" || plan.merged.Listening == nil {
		return
	}
	h := plan.listeningHistory
	h.Latest = plan.merged.Listening
	if err := saveListeningHistory(plan.listeningFile, h); err != nil {
		plan.issues = append(plan.issues, T("Couldn't save playback sync state"))
		return
	}
	incoming, err := decodeListening(h.Latest)
	if err != nil {
		return
	}
	if err = a.onSyncUI(plan.ctx, func() error {
		if davsync.Digest(incoming) == davsync.Digest(a.listeningContent()) {
			a.dav.pendingListening = nil
			return nil
		}
		a.dav.pendingListening = h.Latest
		a.dav.listeningHistory = h
		a.dav.listeningFile = plan.listeningFile
		// Never replace a nonempty queue or the page the listener is browsing.
		// A new empty device may restore quietly, paused, after plugins arrived.
		if a.pl.Current() == nil && !a.pl.Playing() && !a.pl.Loading() && a.route.Get().page == pageHome && davsync.Digest(plan.listeningBefore) == davsync.Digest(a.listeningContent()) {
			a.restoreCloudListening()
		}
		return nil
	}); err != nil {
		return
	}
}

func (a *app) restoreCloudListening() {
	defer bump(a.externalRev)
	l := a.dav.pendingListening
	content, err := decodeListening(l)
	if l == nil {
		return
	}
	if err != nil {
		a.dav.status = T("Couldn't restore cloud playback")
		return
	}
	if a.pl.Playing() || a.pl.Loading() {
		a.dav.status = T("Pause playback before restoring the cloud queue")
		return
	}
	if content.Source != "" && a.libOf(content.Source) == nil {
		a.dav.status = T("Install or enable the cloud music source before restoring")
		return
	}
	if content.Session != nil {
		for _, tr := range content.Session.Queue {
			if a.libOf(tr.Source) == nil {
				a.dav.status = T("Install or enable the cloud music source before restoring")
				return
			}
		}
	}
	if lib := a.libOf(content.Source); lib != nil {
		a.activate(lib)
		// Keep settings/cloud sync open; source-specific pages must not display the
		// previous source's IDs with the restored source.
		switch a.route.Get().page {
		case pageCloudSync, pageSettings, pagePlugins:
			a.route.Update(func(r route) route { r.src = lib.id; return r })
		default:
			a.open(route{page: pageHome, src: lib.id})
		}
	}
	if content.Session != nil {
		a.pl.Restore(*content.Session)
		if content.Session.Radio != "" {
			a.pl.AttachRadio(content.Session.Radio, a.radioFeed(content.Session.Radio))
		}
		a.saveSession()
	}
	a.dav.pendingListening = nil
	h := a.dav.listeningHistory
	h.Local = l
	h.Latest = l
	h.Observed = davsync.Digest(a.listeningContent())
	a.dav.listeningHistory = h
	path := a.dav.listeningFile
	a.dav.saving = true
	go func() {
		err := saveListeningHistory(path, h)
		a.post(func() {
			a.dav.saving = false
			if err != nil {
				a.dav.status = T("Couldn't save playback sync state")
			}
		})
	}()
	a.dav.status = T("Cloud queue and music source restored, paused")
}
