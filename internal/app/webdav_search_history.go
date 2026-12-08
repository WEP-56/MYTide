package app

import (
	"errors"
	"mygo-music/internal/davsync"
	"slices"
)

func searchStateFor(queries []string) *davsync.SearchHistory {
	state := &davsync.SearchHistory{Epoch: 1}
	for i := len(queries) - 1; i >= 0; i-- {
		_ = state.Add(queries[i])
	}
	return state
}
func (a *app) keepSearchHistory(queries []string, query string, clear bool) {
	previous := a.settings
	a.settings.SearchHistory = queries
	if a.dav.config.SyncSearchHistory {
		state := davsync.CloneSearchHistory(a.settings.SearchHistoryState)
		if state == nil {
			state = searchStateFor(previous.SearchHistory)
		}
		var err error
		if clear {
			err = state.Clear()
		} else {
			err = state.Add(query)
		}
		if err != nil {
			a.settings = previous
			a.toast.Set(T("Couldn't update search history"))
			return
		}
		a.settings.SearchHistoryState = state
		a.settings.SearchHistory = state.Queries()
	} else if clear && a.settings.SearchHistoryState != nil {
		// A local-only clear must also forget the plaintext metadata locally,
		// without advancing the shared clear epoch or erasing cloud history.
		state := davsync.CloneSearchHistory(a.settings.SearchHistoryState)
		state.Terms = nil
		a.settings.SearchHistoryState = state
	}
	if err := a.settings.save(); err != nil {
		a.settings = previous
		a.toast.Set(T("Couldn't save search history"))
		return
	}
	bump(a.settingsRev)
	if a.dav.config.SyncSearchHistory {
		a.scheduleWebDAV()
	}
}
func (a *app) prepareSearchHistory(plan *syncPlan, config webDAVConfig) error {
	if !config.SyncSearchHistory {
		return nil
	}
	return a.onSyncUI(plan.ctx, func() error {
		state := davsync.CloneSearchHistory(a.settings.SearchHistoryState)
		if state != nil && state.Validate() != nil {
			return errors.New("invalid local search sync state")
		}
		if state == nil {
			state = searchStateFor(a.settings.SearchHistory)
		} else if !slices.Equal(state.Queries(), a.settings.SearchHistory) {
			// Off-mode changes are local only. On opt-in add recent searches without
			// implicitly propagating a clear that happened while sync was disabled.
			for i := len(a.settings.SearchHistory) - 1; i >= 0; i-- {
				if err := state.Add(a.settings.SearchHistory[i]); err != nil {
					return err
				}
			}
		}
		before := a.settings.SearchHistoryState
		a.settings.SearchHistoryState = state
		if err := a.settings.save(); err != nil {
			a.settings.SearchHistoryState = before
			return err
		}
		plan.local.SearchHistory = davsync.CloneSearchHistory(state)
		plan.local.Version = 2
		plan.syncSearch = true
		return nil
	})
}
func (a *app) finishSearchHistory(plan *syncPlan) {
	if !plan.syncSearch {
		return
	}
	err := a.onSyncUI(plan.ctx, func() error {
		// Merge with current local state, including searches/clears made in flight.
		state := davsync.MergeSearchHistory(plan.merged.SearchHistory, a.settings.SearchHistoryState)
		if state == nil {
			return nil
		}
		previous := a.settings
		a.settings.SearchHistoryState = state
		a.settings.SearchHistory = state.Queries()
		if err := a.settings.save(); err != nil {
			a.settings = previous
			return err
		}
		return nil
	})
	if err != nil {
		plan.issues = append(plan.issues, T("Couldn't save synchronized search history"))
	}
}
