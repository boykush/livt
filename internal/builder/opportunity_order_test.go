package builder

import (
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// Every page that lists opportunities lists them newest first. The story and
// mapping keys sort the other way round, so a list that took its order from the
// cards on it, or from the file names, fails here.
//
// livt:design-rule livt://design-rule/gui/opportunities-newest-first
func TestEveryListOfOpportunitiesIsNewestFirst(t *testing.T) {
	b := outDirsBuilder(t)
	for key, added := range map[string]string{"a-old": "added: 2026-08-01\n", "b-new": "added: 2026-09-01\n", "c-undated": ""} {
		writeFile(t, filepath.Join(b.OpportunitiesDir, key+".md"), "---\nname: "+key+"\n"+added+"---\n\nbody\n")
		writeFile(t, filepath.Join(b.USMDir, key+".yaml"),
			"name: map\nactivities:\n  - key: act\n    name: act\n    steps:\n      - key: step\n        name: step\n        stories:\n"+
				"          - key: s-"+key+"\n            name: s\n          - key: shared\n            name: shared\n")
		writeFile(t, filepath.Join(b.StoriesDir, "s-"+key+".md"), "---\nname: s\n---\n\nbody\n")
		writeFile(t, filepath.Join(b.MappingsDir, "s-"+key+".yaml"), "rules: []\nquestions:\n  - id: Q-01\n    text: q\n")
	}
	writeFile(t, filepath.Join(b.StoriesDir, "shared.md"), "---\nname: shared\n---\n\nbody\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	filter := `data-filter-value="([^"]+)"`
	want := []string{"b-new", "a-old", "c-undated"}
	for _, list := range []struct{ page, pattern string }{
		{"opportunities.html", `href="opportunity/([^"]+)\.html"`},
		{"story-maps.html", `href="story-map/([^"]+)\.html"`},
		{"index.html", filter},
		{"stories.html", filter},
		{"tasks.html", filter},
		{"story/shared.html", `href="\.\./opportunity/([^"]+)\.html"`},
		{"story/shared.html", `href="\.\./story-map/([^"#]+)\.html`},
	} {
		html := readRendered(t, filepath.Join(b.OutDir, list.page))
		var got []string
		for _, m := range regexp.MustCompile(list.pattern).FindAllStringSubmatch(html, -1) {
			if !slices.Contains(got, m[1]) {
				got = append(got, m[1])
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %s = %v, want %v", list.page, list.pattern, got, want)
		}
	}
}
