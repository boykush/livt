package diff

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-01

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// relDirs names the input directories as the repository holds them. Compute
// reads them under the root it is given, which is what a real build does from
// the directory it runs in.
var relDirs = Dirs{
	Opportunities: "opportunities",
	Canvases:      filepath.Join("discoveries", "opportunity-canvases"),
	Mappings:      filepath.Join("discoveries", "example-mappings"),
	Stories:       "stories",
	USM:           filepath.Join("discoveries", "usm"),
	Ubiquitous:    "ubiquitous",
	Automations:   "automations",
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("git %v failed (%v): %s", args, err, out)
	}
}

// commitedRepo is a git repository holding one example mapping, committed.
func committedRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.email", "t@example.com")
	git(t, root, "config", "user.name", "t")
	write(t, filepath.Join(root, relDirs.Mappings, "checkout.yaml"), oneRule)
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "spec")
	return root
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-01/example/EX-03
// One revision compares against the working tree, which is the shape a review
// takes — you are on the branch that makes the change. The head has no hash
// to print because it is not a revision.
func TestComputeDiffsARevisionAgainstTheWorkingTree(t *testing.T) {
	root := committedRepo(t)
	write(t, filepath.Join(root, relDirs.Mappings, "checkout.yaml"), strings.Replace(oneRule, "name: first", "name: second", 1))

	result, err := Range{Base: "HEAD"}.Compute(root, relDirs)
	if err != nil {
		t.Fatal(err)
	}
	if result.Head != "" {
		t.Errorf("head = %q, want empty for the working tree", result.Head)
	}
	if result.Base == "" {
		t.Error("base = empty, want the short hash git resolved")
	}
	change := findURI(t, result.Changes, "livt://mapping/checkout/rule/R-01")
	if change.Became != BecameChanged || result.Changed != 1 {
		t.Errorf("got %s with %d changed, want one changed rule", change.Became, result.Changed)
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-01
// EX-02: a URI the site holds is linked to the page it lands on, and one it
// does not hold is left unlinked rather than pointed at a page nobody built.
func TestComputeLinksOnlyWhatTheSiteHolds(t *testing.T) {
	root := committedRepo(t)
	write(t, filepath.Join(root, relDirs.Mappings, "checkout.yaml"), `rules:
  - id: R-02
    name: replaced the first
`)

	result, err := Range{Base: "HEAD"}.Compute(root, relDirs)
	if err != nil {
		t.Fatal(err)
	}
	added := findURI(t, result.Changes, "livt://mapping/checkout/rule/R-02")
	if added.Page != "mapping/checkout.html#rule-R-02" {
		t.Errorf("added rule page = %q, want the sticky it lands on", added.Page)
	}
	removed := findURI(t, result.Changes, "livt://mapping/checkout/rule/R-01")
	if removed.Status != StatusRemoved || removed.Page != "" {
		t.Errorf("removed rule = %s with page %q, want removed and unlinked", removed.Status, removed.Page)
	}
}

// A revision from before a directory existed is a legitimate side of a diff:
// showing that it held none of a resource is the whole job, so the export must
// not fail on the directories it cannot find.
func TestComputeReadsARevisionMissingWholeDirectories(t *testing.T) {
	root := committedRepo(t)
	write(t, filepath.Join(root, relDirs.Ubiquitous, "cart.md"), "---\nname: Cart\n---\n\nwhat a cart is\n")

	result, err := Range{Base: "HEAD"}.Compute(root, relDirs)
	if err != nil {
		t.Fatal(err)
	}
	if term := findURI(t, result.Changes, "livt://ubiquitous/cart"); term.Status != StatusAdded {
		t.Errorf("term = %s, want added — the base revision had no ubiquitous directory", term.Status)
	}
}

// A term's change shows wherever it is written: in the definition or in the
// explanation.
func TestComputeShowsAChangedDefinitionAndExplanation(t *testing.T) {
	root := committedRepo(t)
	path := filepath.Join(root, relDirs.Ubiquitous, "cart.md")
	write(t, path, "---\nname: Cart\ndefinition: what a cart is\n---\n\nwhy it is one\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "define cart")
	for _, content := range []string{
		"---\nname: Cart\ndefinition: what a cart holds\n---\n\nwhy it is one\n",
		"---\nname: Cart\ndefinition: what a cart is\n---\n\nhow it fills\n",
	} {
		write(t, path, content)
		result, err := Range{Base: "HEAD"}.Compute(root, relDirs)
		if err != nil {
			t.Fatal(err)
		}
		if term := findURI(t, result.Changes, "livt://ubiquitous/cart"); term.Status != StatusModified {
			t.Errorf("term = %s for %q, want modified", term.Status, content)
		}
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-01/example/EX-04
// Both ways a diff can be asked for something unreadable stop the build, and
// each says the thing that fixes it.
func TestComputeFailsWhenThereIsNothingToRead(t *testing.T) {
	root := committedRepo(t)
	for _, tc := range []struct {
		name  string
		root  string
		rev   string
		wants string
	}{
		{"outside a repository", t.TempDir(), "HEAD", "not a git repository"},
		{"revision git cannot find", root, "no-such-rev", `revision "no-such-rev" not found`},
	} {
		_, err := Range{Base: tc.rev}.Compute(tc.root, relDirs)
		if err == nil {
			t.Errorf("%s: no error, want one", tc.name)
			continue
		}
		if !strings.Contains(err.Error(), tc.wants) {
			t.Errorf("%s: error = %q, want it to mention %q", tc.name, err, tc.wants)
		}
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-07
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-10/example/EX-05
// Each revision is read with the reports it held, so the collect station's
// pull request — a report committed and nothing else — reads as the rules it
// automates rather than as a file rewritten top to bottom.
func TestComputeReadsTheReportsEachRevisionHeld(t *testing.T) {
	const rule = "livt://mapping/checkout/rule/R-01"
	root := committedRepo(t)
	reports := filepath.Join(root, relDirs.Automations)
	writeReport(t, reports, report("acme/api", "aaaaaaa"))
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "collect")
	writeReport(t, reports, report("acme/api", "bbbbbbb", cite(rule, "checkout_test.go", 10)))
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "collect again")

	result, err := Range{Base: "HEAD~1", Head: "HEAD"}.Compute(root, relDirs)
	if err != nil {
		t.Fatal(err)
	}
	change := only(t, result.Changes)
	if change.URI != rule || result.Changed != 1 {
		t.Errorf("got %s with %d changed, want the rule the report now cites", change.URI, result.Changed)
	}
	// The mapping is not among the files that changed, so there is no line to open.
	if change.Path != "" || change.Line != 0 {
		t.Errorf("the rule is placed at %s:%d, in a file that did not change", change.Path, change.Line)
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-08/example/EX-03
// An example is read with the rule it illustrates. When only the example moved,
// the rule's own words still come along — unchanged, and not counted.
func TestComputeCarriesTheRuleAnExampleChangedUnder(t *testing.T) {
	root := committedRepo(t)
	write(t, filepath.Join(root, relDirs.Mappings, "checkout.yaml"), oneRule+`      - id: EX-02
        name: another example
`)

	result, err := Range{Base: "HEAD"}.Compute(root, relDirs)
	if err != nil {
		t.Fatal(err)
	}
	rule, held := result.Context["livt://mapping/checkout/rule/R-01"]
	if !held || rule.Title == "" {
		t.Fatalf("context = %v, want the unchanged rule the example hangs off", result.Context)
	}
	if result.Added != 1 || result.Changed != 0 {
		t.Errorf("added %d, changed %d: the rule carried for context was counted", result.Added, result.Changed)
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-10/example/EX-01
// EX-02: a change is placed on the line of its own words, in the file as the
// repository names it. One the head still holds is read on the head's side;
// one gone from the file can only be read where the base had it.
func TestComputePlacesEachChangeOnItsLine(t *testing.T) {
	root := committedRepo(t)
	write(t, filepath.Join(root, relDirs.Mappings, "checkout.yaml"), `rules:
  - id: R-02
    name: replaced the first
`)

	result, err := Range{Base: "HEAD"}.Compute(root, relDirs)
	if err != nil {
		t.Fatal(err)
	}
	const path = "discoveries/example-mappings/checkout.yaml"
	added := findURI(t, result.Changes, "livt://mapping/checkout/rule/R-02")
	if added.Path != path || added.Line != 3 || added.InBase {
		t.Errorf("added rule at %s:%d (in base %v), want %s:3 on the head", added.Path, added.Line, added.InBase, path)
	}
	removed := findURI(t, result.Changes, "livt://mapping/checkout/rule/R-01/example/EX-01")
	if removed.Path != path || removed.Line != 6 || !removed.InBase {
		t.Errorf("removed example at %s:%d (in base %v), want %s:6 on the base", removed.Path, removed.Line, removed.InBase, path)
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-10/example/EX-01
// An item written as a file of its own is placed on its name, wherever the file
// writes it, or on the top of the file when it has none.
func TestComputePlacesAFileOfItsOwnOnItsName(t *testing.T) {
	root := committedRepo(t)
	files := map[string]string{
		filepath.Join(relDirs.Opportunities, "pay.md"):      "---\nrepos:\n  - o/r\nname: pay\n---\nbody\n",
		filepath.Join(relDirs.Canvases, "pay.yaml"):         "canvas:\n  problems:\n    - slow\n",
		filepath.Join(relDirs.USM, "pay.yaml"):              "ubiquitous: []\nname: pay map\n",
		filepath.Join(relDirs.Stories, "checkout.md"):       "---\nname: checkout\n---\nbody\n",
		filepath.Join(relDirs.Ubiquitous, "ctx", "cart.md"): "---\nname: cart\n---\nbody\n",
	}
	for path, content := range files {
		write(t, filepath.Join(root, path), content)
	}

	result, err := Range{Base: "HEAD"}.Compute(root, relDirs)
	if err != nil {
		t.Fatal(err)
	}
	for u, want := range map[string]struct {
		path string
		line int
	}{
		"livt://opportunity/pay":        {"opportunities/pay.md", 4},
		"livt://opportunity-canvas/pay": {"discoveries/opportunity-canvases/pay.yaml", 1},
		"livt://story-map/pay":          {"discoveries/usm/pay.yaml", 2},
		"livt://story/checkout":         {"stories/checkout.md", 2},
		"livt://ubiquitous/ctx/cart":    {"ubiquitous/ctx/cart.md", 2},
	} {
		c := findURI(t, result.Changes, u)
		if c.Path != want.path || c.Line != want.line {
			t.Errorf("%s at %s:%d, want %s:%d", u, c.Path, c.Line, want.path, want.line)
		}
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-10/example/EX-01
// A file of its own is one sticky however long it is, so a change to it opens
// where it changed and not at its name.
func TestComputePlacesAChangedFileWhereItChanged(t *testing.T) {
	canvas := filepath.Join(relDirs.Canvases, "pay.yaml")
	storyMap := filepath.Join(relDirs.USM, "pay.yaml")
	story := filepath.Join(relDirs.Stories, "checkout.md")
	before := map[string]string{
		canvas:   "canvas:\n  problems:\n    - slow\n    - costly\n  budget:\n    - a week\n",
		storyMap: "name: pay map\nactivities:\n  - name: buy\n    steps:\n      - name: pay\n",
		story:    "---\nname: checkout\n---\n\nfirst\n\nsecond\n",
	}
	for _, tc := range []struct {
		name, uri, path, from, to string
		line                      int
	}{
		{"a sticky reworded on a canvas", "livt://opportunity-canvas/pay", canvas, "a week", "a month", 6},
		{"a sticky taken off a canvas", "livt://opportunity-canvas/pay", canvas, "    - costly\n", "", 4},
		{"a step of a story map", "livt://story-map/pay", storyMap, "name: pay\n", "name: settle\n", 5},
		{"a line far down a body", "livt://story/checkout", story, "second", "last", 7},
		{"the last line of a body taken away", "livt://story/checkout", story, "\nsecond\n", "", 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := committedRepo(t)
			for path, content := range before {
				write(t, filepath.Join(root, path), content)
			}
			git(t, root, "add", ".")
			git(t, root, "commit", "-m", "files")
			write(t, filepath.Join(root, tc.path), strings.Replace(before[tc.path], tc.from, tc.to, 1))

			result, err := Range{Base: "HEAD"}.Compute(root, relDirs)
			if err != nil {
				t.Fatal(err)
			}
			c := only(t, result.Changes)
			if c.URI != tc.uri || c.Path != filepath.ToSlash(tc.path) || c.Line != tc.line {
				t.Errorf("%s at %s:%d, want %s at %s:%d", c.URI, c.Path, c.Line, tc.uri, tc.path, tc.line)
			}
		})
	}
}
