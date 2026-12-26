package domain

import (
	"cmp"
	"slices"
	"time"
)

// OpportunityOrder is the order opportunities are listed in, wherever they
// are: the one added last comes first. It holds the date each was added, and
// a key it does not hold — an opportunity whose file gives no date, or a story
// map with no opportunity file — comes after every dated one. Whatever the
// dates leave level is in key order, so a list never moves for a reason a
// reader cannot see.
type OpportunityOrder map[OpportunityKey]time.Time

// NewOpportunityOrder reads the order off the opportunities themselves.
func NewOpportunityOrder(opportunities []*Opportunity) OpportunityOrder {
	order := make(OpportunityOrder, len(opportunities))
	for _, o := range opportunities {
		if !o.Added.IsZero() {
			order[o.Key] = o.Added
		}
	}
	return order
}

// Compare is negative when a is listed before b.
//
// livt:design-rule livt://design-rule/gui/opportunities-newest-first
func (o OpportunityOrder) Compare(a, b OpportunityKey) int {
	// A missing key reads as the zero time, which is before any date.
	return cmp.Or(o[b].Compare(o[a]), cmp.Compare(a.Value, b.Value))
}

// SortStoryMaps puts maps in the order of the opportunities they are drawn for.
func (o OpportunityOrder) SortStoryMaps(maps []*StoryMap) {
	slices.SortStableFunc(maps, func(a, b *StoryMap) int {
		return o.Compare(a.OpportunityKey, b.OpportunityKey)
	})
}
