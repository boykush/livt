package builder

import (
	"strings"
	"testing"

	"github.com/boykush/livt/internal/uri"
)

// Where the list of each kind of livt resource is, when the kind is
// contained in an opportunity. A story map and a canvas are the opportunity's
// own view and are not contained in it; a term and a design rule belong to no
// opportunity; an example is read under its rule and has no list of its own.
var listOfWhatAnOpportunityContains = map[uri.Kind]string{
	uri.KindStory:    "stories.html",
	uri.KindMapping:  "index.html",
	uri.KindRule:     "tasks.html",
	uri.KindQuestion: "tasks.html",
	uri.KindExample:  "",

	uri.KindOpportunity:       "",
	uri.KindOpportunityCanvas: "",
	uri.KindStoryMap:          "",
	uri.KindTerm:              "",
	uri.KindDesignRule:        "",
}

// The rule is about every list of livt resources an opportunity contains, so
// it is held over every kind a livt URI names: a kind added later has to say
// here whether it has such a list, and that list has to narrow. The filter
// bar itself points at the design rule; this test only checks it is there.
func TestEveryListOfWhatAnOpportunityContainsNarrowsByOpportunity(t *testing.T) {
	b := filledBuilder(t)
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	checked := map[string]bool{}
	for _, shape := range uri.Shapes {
		page, known := listOfWhatAnOpportunityContains[shape.Kind]
		if !known {
			t.Errorf("%s: not said whether an opportunity contains it, and where it is listed", shape.Kind)
			continue
		}
		if page == "" || checked[page] {
			continue
		}
		checked[page] = true
		if html := readPage(t, b, page); !strings.Contains(html, `data-filter-param="opportunity"`) {
			t.Errorf("%s lists %ss and does not narrow by opportunity", page, shape.Kind)
		}
	}
	if len(checked) == 0 {
		t.Fatal("no list was checked")
	}
}
