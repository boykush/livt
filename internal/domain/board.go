package domain

import "slices"

// Board is one surface with what belongs together on it as frames, the way a
// team keeps one whiteboard file per opportunity. Only an opportunity has a
// board of its own; everything that has none shares one more, the board whose
// Opportunity is nil.
type Board struct {
	Opportunity *Opportunity
	Groups      []BoardGroup
	// Loose are the example mappings on no story map, after every group. An
	// opportunity's own mappings are all in its group, so only the shared
	// board has any.
	Loose []StoryKey
}

// BoardGroup is what lies near each other: the canvas and the story map filed
// under one opportunity key, and the example mappings of its stories in the
// order the map has them.
type BoardGroup struct {
	Key      OpportunityKey
	Canvas   bool
	Map      *StoryMap
	Mappings []StoryKey
}

// Name is what the board is called: its story map, and its opportunity while no
// map is drawn. The shared board has no name of the livt repository's own, so
// it is empty there and the page gives it one.
func (b Board) Name() string {
	if b.Opportunity == nil {
		return ""
	}
	for _, g := range b.Groups {
		if g.Map != nil {
			return g.Map.DisplayName()
		}
	}
	return b.Opportunity.DisplayName()
}

// Mappings is every example mapping on the board, in the order they lie on it.
func (b Board) Mappings() []StoryKey {
	var keys []StoryKey
	for _, g := range b.Groups {
		keys = append(keys, g.Mappings...)
	}
	return append(keys, b.Loose...)
}

// DeriveBoards places every canvas, story map and example mapping on a board.
// The boards come in the order opportunities are listed in, with the shared one
// last and only when something is left for it.
func DeriveBoards(opportunities []*Opportunity, canvases []OpportunityKey, maps []*StoryMap, mappings []StoryKey, stories []*Story, order OpportunityOrder) []Board {
	held := make(map[StoryKey]bool, len(mappings))
	for _, k := range mappings {
		held[k] = true
	}
	mapOf := make(map[OpportunityKey]*StoryMap, len(maps))
	for _, sm := range maps {
		mapOf[sm.OpportunityKey] = sm
	}
	joined := DeriveOpportunityStories(maps, stories, order)
	placed := make(map[StoryKey]bool, len(mappings))
	group := func(key OpportunityKey) BoardGroup {
		g := BoardGroup{Key: key, Canvas: slices.Contains(canvases, key), Map: mapOf[key]}
		for _, s := range joined.ByOpportunity[key] {
			if held[s.Key] {
				g.Mappings = append(g.Mappings, s.Key)
				placed[s.Key] = true
			}
		}
		return g
	}

	var boards []Board
	known := make(map[OpportunityKey]bool, len(opportunities))
	sorted := slices.Clone(opportunities)
	slices.SortStableFunc(sorted, func(a, b *Opportunity) int { return order.Compare(a.Key, b.Key) })
	for _, o := range sorted {
		known[o.Key] = true
		if g := group(o.Key); g.Canvas || g.Map != nil || len(g.Mappings) > 0 {
			boards = append(boards, Board{Opportunity: o, Groups: []BoardGroup{g}})
		}
	}

	var rest []OpportunityKey
	for _, sm := range maps {
		rest = append(rest, sm.OpportunityKey)
	}
	rest = append(rest, canvases...)
	slices.SortFunc(rest, order.Compare)
	var shared Board
	for _, key := range slices.Compact(rest) {
		if !known[key] {
			shared.Groups = append(shared.Groups, group(key))
		}
	}
	for _, k := range mappings {
		if !placed[k] {
			shared.Loose = append(shared.Loose, k)
		}
	}
	if len(shared.Groups)+len(shared.Loose) > 0 {
		boards = append(boards, shared)
	}
	return boards
}
