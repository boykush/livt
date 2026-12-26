package mcp

import (
	"path/filepath"
	"slices"
	"testing"
)

// Every tool that lists opportunities, or what is filed one per opportunity,
// lists them newest first. The keys sort the other way round, so a list in key
// order fails here.
//
// livt:design-rule livt://design-rule/opportunities-newest-first
func TestEveryListOfOpportunitiesIsNewestFirst(t *testing.T) {
	cfg := Config{Root: t.TempDir()}
	for key, added := range map[string]string{"a-old": "added: 2026-08-01\n", "b-new": "added: 2026-09-01\n", "c-undated": ""} {
		writeFile(t, filepath.Join(cfg.opportunitiesDir(), key+".md"), "---\nname: "+key+"\n"+added+"---\n\nbody\n")
		writeFile(t, filepath.Join(cfg.usmDir(), key+".yaml"),
			"name: map\nactivities:\n  - key: act\n    name: act\n    steps:\n      - key: step\n        name: step\n        stories:\n          - key: shared\n            name: shared\n")
	}
	writeFile(t, filepath.Join(cfg.storiesDir(), "shared.md"), "---\nname: shared\n---\n\nbody\n")

	opportunities, err := cfg.opportunities()
	if err != nil {
		t.Fatal(err)
	}
	storyMaps, err := cfg.storyMaps()
	if err != nil {
		t.Fatal(err)
	}
	ofStories, err := cfg.storyOpportunities()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, o := range opportunities {
		got["opportunities"] = append(got["opportunities"], o.Key)
	}
	for _, m := range storyMaps {
		got["story maps"] = append(got["story maps"], m.OpportunityKey)
	}
	for _, o := range ofStories["shared"] {
		got["a story's opportunities"] = append(got["a story's opportunities"], o.Key)
	}
	want := []string{"b-new", "a-old", "c-undated"}
	for _, list := range []string{"opportunities", "story maps", "a story's opportunities"} {
		if !slices.Equal(got[list], want) {
			t.Errorf("%s = %v, want %v", list, got[list], want)
		}
	}
}
