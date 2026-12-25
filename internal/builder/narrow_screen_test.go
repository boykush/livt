package builder

import (
	"strings"
	"testing"
)

// A page that sits beside the sidebar at every width is a strip a character or
// two wide on a phone. Each one stacks under it below the md breakpoint, and a
// page added later with the sidebar has to as well.
func TestPagesWithTheSidebarStackUnderItOnANarrowScreen(t *testing.T) {
	b := filledBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, page := range pages {
		html := readPage(t, b, page)
		before, _, found := strings.Cut(html, "<aside ")
		if !found {
			continue
		}
		checked++
		wrapper := before[strings.LastIndex(before, "<div "):]
		if !strings.Contains(wrapper, `class="md:flex `) {
			t.Errorf("%s keeps the sidebar beside it at every width: %s", page, strings.TrimSpace(wrapper))
		}
	}
	if checked == 0 {
		t.Fatal("no page has the sidebar, so nothing was checked")
	}
}
