package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/i18n"
)

func TestComponentStatesAreWrittenFromTheSitesOwnTemplates(t *testing.T) {
	for _, lang := range i18n.Langs {
		dir := t.TempDir()
		if err := WriteComponentStates(dir, lang); err != nil {
			t.Fatal(err)
		}
		for _, state := range ComponentStates() {
			html, err := os.ReadFile(filepath.Join(dir, state.Component, state.State+".html"))
			if err != nil {
				t.Fatal(err)
			}
			if (state.Component == "sticky" || state.Component == "list-item") && !strings.Contains(string(html), "border-l-4") && !strings.Contains(string(html), " sticky-corner") {
				t.Errorf("%s/%s (%s): the resource is not on the page", state.Component, state.State, lang)
			}
			if (state.Component == "body-text" || state.Component == "body-text-diff") && !strings.Contains(string(html), `class="prose `) {
				t.Errorf("%s/%s (%s): the body is not on the page", state.Component, state.State, lang)
			}
			if state.Component == "filter" && !strings.Contains(string(html), "data-filter-bar") {
				t.Errorf("%s/%s (%s): the filter bar is not on the page", state.Component, state.State, lang)
			}
			if state.Component == "resource-link" && !strings.Contains(string(html), `href="#opportunity"`) {
				t.Errorf("%s/%s (%s): the link is not on the page", state.Component, state.State, lang)
			}
			if state.Component == "page-link" && strings.Contains(string(html), `class="page-link `) == (state.State == "no-page") {
				t.Errorf("%s/%s (%s): only a resource with a page has the link", state.Component, state.State, lang)
			}
			if state.Component == "sticky-link" && !strings.Contains(string(html), `class="sticky-link `) {
				t.Errorf("%s/%s (%s): the link is not on the page", state.Component, state.State, lang)
			}
			if state.Component == "page-subject" && !strings.Contains(string(html), "</h1>") {
				t.Errorf("%s/%s (%s): the name is not on the page", state.Component, state.State, lang)
			}
			if state.Component == "board-frame" && strings.Count(string(html), `class="frame-name"`) != 1 {
				t.Errorf("%s/%s (%s): the frame is not on the page", state.Component, state.State, lang)
			}
			if state.Component == "board" && strings.Count(string(html), `class="frame-name"`) != 4 {
				t.Errorf("%s/%s (%s): the frames are not on the page", state.Component, state.State, lang)
			}
			if state.Component == "copy-url" && !strings.Contains(string(html), "data-copy-link title=") {
				t.Errorf("%s/%s (%s): the control is not on the page", state.Component, state.State, lang)
			}
			if state.Component == "search" && !strings.Contains(string(html), "data:application/json;base64,") {
				t.Errorf("%s/%s (%s): the page does not carry what is searched", state.Component, state.State, lang)
			}
			if state.Component == "side-menu" && !strings.Contains(string(html), "tasks.html") {
				t.Errorf("%s/%s (%s): the side menu is not on the page", state.Component, state.State, lang)
			}
		}
	}
}

// A filter shows ten values, and the rest stay on the page for its button to
// open.
func TestFilterFoldsTheValuesPastTheTenth(t *testing.T) {
	dir := t.TempDir()
	if err := WriteComponentStates(dir, i18n.Ja); err != nil {
		t.Fatal(err)
	}
	for state, want := range map[string]struct{ shown, folded int }{
		"many-values":    {10, 4},
		"by-opportunity": {3, 0},
	} {
		html := readRendered(t, filepath.Join(dir, "filter", state+".html"))
		shown := strings.Count(html, `aria-pressed="false"`) - strings.Count(html, `aria-pressed="false" hidden`)
		folded := strings.Count(html, `aria-pressed="false" hidden`)
		if shown != want.shown || folded != want.folded {
			t.Errorf("%s: %d values shown and %d folded, want %d and %d", state, shown, folded, want.shown, want.folded)
		}
		if got := strings.Contains(html, "ほか 4 件</button>"); got != (want.folded > 0) {
			t.Errorf("%s: button that opens the rest on the page = %v", state, got)
		}
	}
}
