package davsync

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

const SearchHistoryLimit = 20

type SearchTerm struct {
	Query string `json:"query"`
	Clock uint64 `json:"clock"`
	Event string `json:"event"`
}

// Clear advances Epoch: searches on an unaware offline device cannot resurrect
// cleared entries. New searches after observing the clear use its new epoch.
type SearchHistory struct {
	Epoch uint64       `json:"epoch"`
	Terms []SearchTerm `json:"terms,omitempty"`
}

func (h *SearchHistory) Validate() error {
	if h == nil {
		return nil
	}
	if h.Epoch == 0 || h.Epoch > 1<<53 || len(h.Terms) > SearchHistoryLimit {
		return errors.New("invalid search history")
	}
	seen := map[string]bool{}
	for _, t := range h.Terms {
		if t.Query == "" || t.Query != strings.TrimSpace(t.Query) || !utf8.ValidString(t.Query) || len(t.Query) > 2048 || seen[t.Query] || t.Clock == 0 || t.Clock > 1<<53 || !deviceName.MatchString(t.Event) {
			return errors.New("invalid search history item")
		}
		seen[t.Query] = true
	}
	return nil
}
func CloneSearchHistory(h *SearchHistory) *SearchHistory {
	if h == nil {
		return nil
	}
	return &SearchHistory{h.Epoch, slices.Clone(h.Terms)}
}
func searchTermNewer(a, b SearchTerm) bool {
	if a.Clock != b.Clock {
		return a.Clock > b.Clock
	}
	if a.Event != b.Event {
		return a.Event > b.Event
	}
	return a.Query > b.Query
}
func MergeSearchHistory(a, b *SearchHistory) *SearchHistory {
	if a == nil {
		return CloneSearchHistory(b)
	}
	if b == nil {
		return CloneSearchHistory(a)
	}
	if a.Epoch > b.Epoch {
		return CloneSearchHistory(a)
	}
	if b.Epoch > a.Epoch {
		return CloneSearchHistory(b)
	}
	terms := map[string]SearchTerm{}
	for _, h := range []*SearchHistory{a, b} {
		for _, t := range h.Terms {
			old, ok := terms[t.Query]
			if !ok || searchTermNewer(t, old) {
				terms[t.Query] = t
			}
		}
	}
	result := &SearchHistory{Epoch: a.Epoch}
	for _, t := range terms {
		result.Terms = append(result.Terms, t)
	}
	slices.SortFunc(result.Terms, func(a, b SearchTerm) int {
		if searchTermNewer(a, b) {
			return -1
		}
		if searchTermNewer(b, a) {
			return 1
		}
		return 0
	})
	if len(result.Terms) > SearchHistoryLimit {
		result.Terms = result.Terms[:SearchHistoryLimit]
	}
	return result
}
func (h *SearchHistory) Queries() []string {
	if h == nil {
		return nil
	}
	var q []string
	for _, t := range h.Terms {
		q = append(q, t.Query)
	}
	return q
}
func (h *SearchHistory) Add(q string) error {
	q = strings.TrimSpace(q)
	if q == "" || len(q) > 2048 || !utf8.ValidString(q) {
		return errors.New("invalid search query")
	}
	if h.Epoch == 0 {
		h.Epoch = 1
	}
	clock := uint64(1)
	for _, t := range h.Terms {
		clock = max(clock, t.Clock+1)
	}
	if clock > 1<<53 {
		return errors.New("search history revision exhausted")
	}
	h.Terms = slices.DeleteFunc(h.Terms, func(t SearchTerm) bool { return t.Query == q })
	h.Terms = append([]SearchTerm{{q, clock, NewEvent()}}, h.Terms...)
	if len(h.Terms) > SearchHistoryLimit {
		h.Terms = h.Terms[:SearchHistoryLimit]
	}
	return nil
}
func (h *SearchHistory) Clear() error {
	if h.Epoch >= 1<<53 {
		return errors.New("search history revision exhausted")
	}
	h.Epoch = max(uint64(1), h.Epoch) + 1
	h.Terms = nil
	return nil
}
