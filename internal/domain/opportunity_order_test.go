package domain

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestOpportunityOrderPutsTheNewestFirst(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 8, d, 0, 0, 0, 0, time.UTC) }
	order := NewOpportunityOrder([]*Opportunity{
		{Key: OpportunityKey{Value: "a-undated"}},
		{Key: OpportunityKey{Value: "b-old"}, Added: day(1)},
		{Key: OpportunityKey{Value: "d-same-day"}, Added: day(2)},
		{Key: OpportunityKey{Value: "c-same-day"}, Added: day(2)},
		{Key: OpportunityKey{Value: "e-new"}, Added: day(3)},
	})

	var maps []*StoryMap
	for _, key := range []string{"b-old", "z-map-only", "c-same-day", "a-undated", "e-new", "d-same-day"} {
		maps = append(maps, &StoryMap{OpportunityKey: OpportunityKey{Value: key}})
	}
	order.SortStoryMaps(maps)

	var got []string
	for _, m := range maps {
		got = append(got, m.OpportunityKey.Value)
	}
	want := []string{"e-new", "c-same-day", "d-same-day", "b-old", "a-undated", "z-map-only"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

// A livt repository written before the date existed keeps the key order it had.
func TestOpportunityOrderWithNoDatesIsKeyOrder(t *testing.T) {
	keys := []OpportunityKey{{Value: "c"}, {Value: "a"}, {Value: "b"}}
	slices.SortFunc(keys, NewOpportunityOrder(nil).Compare)
	if want := []OpportunityKey{{Value: "a"}, {Value: "b"}, {Value: "c"}}; !reflect.DeepEqual(keys, want) {
		t.Errorf("order = %v, want %v", keys, want)
	}
}
