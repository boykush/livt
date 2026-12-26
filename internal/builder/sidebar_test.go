package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/i18n"
)

func renderSidebar(t *testing.T, sb Sidebar) string {
	t.Helper()
	var out strings.Builder
	if err := templates(i18n.Default).ExecuteTemplate(&out, "sidebar", sb); err != nil {
		t.Fatal(err)
	}
	// The wordmark leads to index.html whatever the nav lists.
	_, nav, found := strings.Cut(out.String(), "<nav ")
	if !found {
		t.Fatal("the sidebar has no nav")
	}
	return nav
}

func TestSidebarListsAKindOfResourceOnlyWhenThereIsOne(t *testing.T) {
	kinds := map[string]Sidebar{
		"index.html":         {Mappings: 1},
		"opportunities.html": {Opportunities: 1},
		"story-maps.html":    {StoryMaps: 1},
		"stories.html":       {Stories: 1},
		"ubiquitous.html":    {Terms: 1},
		"design-rules.html":  {DesignRules: 1},
	}
	for held, sb := range kinds {
		nav := renderSidebar(t, sb)
		for page := range kinds {
			if got, want := strings.Contains(nav, `href="`+page+`"`), page == held; got != want {
				t.Errorf("holding only what %s lists, the nav leads to %s: %v, want %v", held, page, got, want)
			}
		}
	}
}

// Tasks is not a resource, and none left is worth saying. The line above it is
// there only when it has something to divide Tasks from.
func TestSidebarKeepsTasksAtZeroUnderALine(t *testing.T) {
	for _, c := range []struct {
		name string
		sb   Sidebar
		line bool
	}{
		{"with a resource", Sidebar{Stories: 1}, true},
		{"with nothing", Sidebar{}, false},
	} {
		nav := renderSidebar(t, c.sb)
		if !strings.Contains(nav, `href="tasks.html"`) {
			t.Errorf("%s: the nav does not lead to tasks", c.name)
		}
		if got := strings.Contains(nav, "data-nav-divider"); got != c.line {
			t.Errorf("%s: a line above tasks: %v, want %v", c.name, got, c.line)
		}
	}
}

// A list left out of the nav is still written, so a link to it keeps working.
func TestListsLeftOutOfTheSidebarAreStillWritten(t *testing.T) {
	b := designRulesBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"index.html", "opportunities.html", "story-maps.html", "stories.html", "ubiquitous.html", "design-rules.html"} {
		if _, err := os.Stat(filepath.Join(b.OutDir, page)); err != nil {
			t.Error(err)
		}
	}
}
