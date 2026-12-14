package player

import "mygo-music/internal/music"

// PlayNext returns 0 for a new queue, 1 for an insertion and 2 for a skip.
func (p *Player) PlayNext(t music.Track) int {
	empty := len(p.order) == 0 || p.at < 0
	if p.PlayNextBatch([]music.Track{t}) == 0 {
		return 2
	}
	if empty {
		return 0
	}
	return 1
}

func (p *Player) Enqueue(t music.Track) bool { return p.EnqueueBatch([]music.Track{t}) > 0 }

// PlayNextBatch moves existing songs and inserts new ones in input order.
func (p *Player) PlayNextBatch(tracks []music.Track) int { return p.insertBatch(tracks, true) }

// EnqueueBatch appends only songs not already in the queue.
func (p *Player) EnqueueBatch(tracks []music.Track) int { return p.insertBatch(tracks, false) }

func (p *Player) insertBatch(tracks []music.Track, next bool) int {
	type key struct{ source, id string }
	keyOf := func(t *music.Track) key { return key{t.Source, t.ID} }
	empty := len(p.order) == 0 || p.at < 0
	// Index only requested songs so a single-song edit uses constant extra lookup space.
	existing := make(map[key]int, len(tracks))
	for i := range tracks {
		existing[keyOf(&tracks[i])] = -1
	}
	seen := make(map[key]bool)
	if !empty {
		seen[keyOf(&p.queue[p.order[p.at]])] = true
		for i := range p.queue {
			k := keyOf(&p.queue[i])
			if index, ok := existing[k]; ok && index < 0 {
				existing[k] = i
			}
		}
	}
	var fresh []music.Track
	var insert []int
	moved := make(map[int]bool)
	for i := range tracks {
		t := &tracks[i]
		if t.Unavailable {
			continue
		}
		k := keyOf(t)
		if seen[k] {
			continue
		}
		seen[k] = true
		qi := existing[k]
		if qi >= 0 {
			if !next {
				continue
			}
			moved[qi] = true
		} else {
			qi = len(p.queue) + len(fresh)
			fresh = append(fresh, *t)
		}
		insert = append(insert, qi)
	}
	if len(insert) == 0 {
		return 0
	}
	if empty {
		// Preserve the explicit selection order without changing the shuffle preference.
		p.playQueue(fresh, 0, forward, false)
		return len(fresh)
	}
	at := p.at
	order := make([]int, 0, len(p.order)+len(fresh))
	for r, qi := range p.order {
		if moved[qi] {
			continue
		}
		order = append(order, qi)
		if r == p.at && next {
			at = len(order) - 1
			order = append(order, insert...)
		}
	}
	if !next {
		order = append(order, insert...)
	}
	if len(fresh) > 0 {
		p.queue = append(p.queue, fresh...)
	}
	p.at = at
	p.order = order
	p.refreshAhead()
	p.notifyChanged()
	return len(insert)
}

func (p *Player) RemoveOrder(r int) bool { return p.RemoveOrders([]int{r}) > 0 }

// RemoveOrders takes positions in the original play order, even in shuffle mode.
func (p *Player) RemoveOrders(positions []int) int {
	drop := make(map[int]bool)
	for _, r := range positions {
		if r >= 0 && r < len(p.order) && r != p.at {
			drop[p.order[r]] = true
		}
	}
	if len(drop) == 0 {
		return 0
	}
	remap := make([]int, len(p.queue))
	queue := make([]music.Track, 0, len(p.queue)-len(drop))
	for i := range p.queue {
		if !drop[i] {
			remap[i] = len(queue)
			queue = append(queue, p.queue[i])
		}
	}
	order := make([]int, 0, len(p.order)-len(drop))
	at := p.at
	for r, qi := range p.order {
		if drop[qi] {
			continue
		}
		if r == p.at {
			at = len(order)
		}
		order = append(order, remap[qi])
	}
	p.queue, p.order, p.at = queue, order, at
	p.refreshAhead()
	p.notifyChanged()
	return len(drop)
}
