package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/i18n"
)

func TestPatternStatesAreWrittenFromTheSitesOwnTemplates(t *testing.T) {
	for _, lang := range i18n.Langs {
		dir := t.TempDir()
		if err := WritePatternStates(dir, lang); err != nil {
			t.Fatal(err)
		}
		for _, state := range PatternStates() {
			html, err := os.ReadFile(filepath.Join(dir, state.Pattern, state.State+".html"))
			if err != nil {
				t.Fatal(err)
			}
			if state.Pattern == "narrow-a-list" && !strings.Contains(string(html), "data-filter-bar") {
				t.Errorf("%s/%s (%s): the filter bar is not on the page", state.Pattern, state.State, lang)
			}
			if state.Pattern == "move-between-lists" && !strings.Contains(string(html), "tasks.html") {
				t.Errorf("%s/%s (%s): the side menu is not on the page", state.Pattern, state.State, lang)
			}
		}
	}
}
