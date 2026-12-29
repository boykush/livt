package builder

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-01
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-02
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-06

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/uri"
)

func ruleChange(id string, became diff.Became) diff.Change {
	return diff.Change{
		URI:    "livt://mapping/checkout/rule/" + id,
		Kind:   uri.KindRule,
		Parent: "livt://mapping/checkout",
		Title:  id,
		Became: became,
		Lines:  []diff.Line{{Op: diff.OpAdd, Field: diff.Field{Value: "a rule"}}},
	}
}

func renderedDiff(t *testing.T, result *diff.Result) string {
	t.Helper()
	b := emptyDirsBuilder(t)
	b.diffResult = result
	if err := b.buildDiff(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(b.OutDir, diffPage))
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-01/example/EX-01
// A build given no revisions renders the site it always did. The page is not
// merely unlinked — it is not there, so an output directory reused from a
// diff build cannot go on serving a comparison nobody asked for.
func TestBuildWithoutRevisionsLeavesNoDiffPage(t *testing.T) {
	b := emptyDirsBuilder(t)
	stale := filepath.Join(b.OutDir, diffPage)
	writeFile(t, stale, "<html>an earlier run's diff</html>")

	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("%s survived a build given no revisions (stat error: %v)", diffPage, err)
	}
	index, err := os.ReadFile(filepath.Join(b.OutDir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(index), diffPage) {
		t.Error("the sidebar links a diff on a build that was given no revisions")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-01/example/EX-02
// The page says which revisions it was built between, since the range was
// given to the build and is nowhere else on the site.
func TestBuildDiffNamesTheRevisionsItCompared(t *testing.T) {
	page := renderedDiff(t, &diff.Result{Base: "abc1234", Changes: []diff.Change{ruleChange("R-01", diff.BecameAdded)}, Added: 1})

	if !strings.Contains(page, "abc1234") {
		t.Error("the page does not say which revisions it compared")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-04
// The diff takes no entry in the nav. It is not a kind of thing the livt
// repository holds — it is something said about the things it does — and an
// entry beside the five resource types would read as a sixth.
func TestBuildDiffTakesNoSidebarEntry(t *testing.T) {
	var out strings.Builder
	if err := templates(i18n.Default).ExecuteTemplate(&out, "sidebar", Sidebar{}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), diffPage) {
		t.Error("the sidebar carries a diff entry")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-03
// The way into the diff is the thing that changed. Reading a board, you want
// to know whether this rule is new — and from there, what it used to say.
func TestAChangedRuleIsMarkedOnItsBoardAndLeadsIntoTheDiff(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.resetGeneratedDirs(); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"), "rules:\n  - id: R-01\n    name: changed\n  - id: R-02\n    name: untouched\n")
	b.diffByURI = map[string]diff.Became{"livt://mapping/checkout/rule/R-01": diff.BecameChanged}

	if _, _, _, err := b.buildMappings(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(b.OutDir, "mapping", "checkout.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(out)

	if !strings.Contains(page, `href="../diff.html#mapping/checkout/rule/R-01"`) {
		t.Error("the changed rule's sticky does not lead into the diff")
	}
	if strings.Contains(page, "mapping/checkout/rule/R-02") {
		t.Error("an unchanged rule is marked as though it had changed")
	}
}

// A build given no revisions marks nothing. Every page renders the mark through
// {{with}}, so this is the same absence that keeps the boards unchanged.
func TestABoardCarriesNoMarksWithoutADiff(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.resetGeneratedDirs(); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"), "rules:\n  - id: R-01\n    name: a rule\n")

	if _, _, _, err := b.buildMappings(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(b.OutDir, "mapping", "checkout.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), diffPage) {
		t.Error("a board built without revisions points at a diff")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-02/example/EX-05
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-08/example/EX-01
// Rules, examples and questions gather under the mapping they hang off. A
// mapping whose own fields did not change is listed once, as the heading for
// the ones that did — not once per child.
func TestBuildDiffGathersMappingChildrenUnderOneMapping(t *testing.T) {
	page := renderedDiff(t, &diff.Result{
		Base: "abc1234",
		Changes: []diff.Change{
			ruleChange("R-01", diff.BecameAdded),
			ruleChange("R-02", diff.BecameChanged),
		},
		Added: 1, Changed: 1,
	})

	if got := strings.Count(page, "livt://mapping/checkout<"); got != 1 {
		t.Errorf("the mapping heads its rules %d times, want once", got)
	}
	for _, id := range []string{"R-01", "R-02"} {
		if !strings.Contains(page, "livt://mapping/checkout/rule/"+id) {
			t.Errorf("rule %s is not listed under its mapping", id)
		}
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-02
// A removed URI has nowhere to go. The site holds no page for it, so it is
// rendered as text rather than as a link that would land on a 404.
func TestBuildDiffLeavesARemovedURIUnlinked(t *testing.T) {
	removed := ruleChange("R-01", diff.BecameWithdrawn)
	removed.Lines = []diff.Line{{Op: diff.OpDel, Field: diff.Field{Value: "a rule"}}}
	page := renderedDiff(t, &diff.Result{Base: "abc1234", Changes: []diff.Change{removed}, Withdrawn: 1})

	if strings.Contains(page, `href="mapping/checkout.html#rule-R-01"`) {
		t.Error("a removed URI is linked to a page the site does not hold")
	}
	if !strings.Contains(page, "livt://mapping/checkout/rule/R-01") {
		t.Error("a removed URI is not listed at all")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-02/example/EX-04
// With nothing between the revisions, the page says so rather than rendering
// an empty frame a reader would take for a build that went wrong.
func TestBuildDiffSaysWhenNothingChanged(t *testing.T) {
	page := renderedDiff(t, &diff.Result{Base: "abc1234"})

	if !strings.Contains(page, "Nothing changed between these revisions.") {
		t.Error("an empty diff does not say that nothing changed")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-06/example/EX-02
// What livt spells in a file — a status, an automation — reaches the page in
// the words the site already uses for it, in the site's own language.
// "accepted" is how the file is written, not how the rule is read.
func TestBuildDiffPutsTheSitesOwnWordsOnLivtsFields(t *testing.T) {
	changed := ruleChange("R-01", diff.BecameChanged)
	changed.Lines = []diff.Line{
		{Op: diff.OpDel, Field: diff.Field{Label: diff.LabelStatus, Translate: true, Value: "diff.status.proposed"}},
		{Op: diff.OpAdd, Field: diff.Field{Label: diff.LabelStatus, Translate: true, Value: "diff.status.accepted"}},
		{Op: diff.OpAdd, Field: diff.Field{Label: diff.LabelAutomated, Translate: true, Value: "acme/api"}},
	}
	result := &diff.Result{Base: "abc1234", Changes: []diff.Change{changed}, Changed: 1}

	b := emptyDirsBuilder(t)
	b.Lang = i18n.Ja
	b.diffResult = result
	if err := b.buildDiff(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(b.OutDir, diffPage))
	if err != nil {
		t.Fatal(err)
	}
	page := string(out)

	for _, want := range []string{"状態: 提案された", "状態: 合意された", "テストで自動化済み: acme/api"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page does not read %q", want)
		}
	}
	if strings.Contains(page, "diff.status.") || strings.Contains(page, diff.LabelAutomated) || strings.Contains(page, "status: accepted") {
		t.Error("the page shows a message key or the file's own spelling")
	}
}

// A reports directory the livt repository holds is read at both revisions.
// One --reports points elsewhere has no revisions for git to export, and read
// under an export it would name a path that is not there.
func TestTheDiffReadsOnlyReportsTheRepositoryHolds(t *testing.T) {
	for _, tc := range []struct {
		reports string
		want    string
	}{
		{"automations", "automations"},
		{filepath.Join(t.TempDir(), "automations"), ""},
		{filepath.Join("..", "automations"), ""},
	} {
		b := Builder{AutomationsDir: tc.reports}
		if got := b.diffDirs().Automations; got != tc.want {
			t.Errorf("--reports %s: the diff reads %q, want %q", tc.reports, got, tc.want)
		}
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-05
// What left the board goes back on it, in the language the board already has
// for a sticky that is not agreed. A count says something went and nothing
// about what it said, which is the reviewer's actual question.
func TestABoardPutsBackWhatLeftItInThisDiff(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.resetGeneratedDirs(); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"),
		"rules:\n  - id: R-01\n    name: still spec\n  - id: R-02\n    name: no longer spec\n    status: retired\n"+
			"  - id: R-03\n    name: closed long ago\n    status: retired\n")
	// R-02 was retired in this range and R-04 deleted outright; R-03 closed
	// before it and is no business of this diff.
	b.diffResult = &diff.Result{Changes: []diff.Change{
		{URI: "livt://mapping/checkout/rule/R-02", Parent: "livt://mapping/checkout", Kind: uri.KindRule, Status: diff.StatusModified, Became: diff.BecameWithdrawn},
		{URI: "livt://mapping/checkout/rule/R-04", Parent: "livt://mapping/checkout", Kind: uri.KindRule, Status: diff.StatusRemoved, Became: diff.BecameWithdrawn,
			Lines: []diff.Line{{Op: diff.OpDel, Field: diff.Field{Value: "deleted outright"}}}},
	}}
	b.diffByURI = map[string]diff.Became{
		"livt://mapping/checkout/rule/R-02": diff.BecameWithdrawn,
		"livt://mapping/checkout/rule/R-04": diff.BecameWithdrawn,
	}

	if _, _, _, err := b.buildMappings(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(b.OutDir, "mapping", "checkout.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(out)

	for _, want := range []string{"no longer spec", "deleted outright"} {
		if !strings.Contains(page, want) {
			t.Errorf("the board does not put back %q", want)
		}
	}
	if strings.Contains(page, "closed long ago") {
		t.Error("a rule closed before this range was put back; it left before the diff did")
	}
	// One sticky, one word. Retiring a rule is a modified record, so the old
	// cut wore both "Changed" and a second stamp saying it was retired — one
	// thing said twice, and the reader left to pick which is the answer.
	if got := strings.Count(page, ">Withdrawn</a>"); got != 2 {
		t.Errorf("%d stickies read as withdrawn, want the two this range lost", got)
	}
	if strings.Contains(page, ">Changed</a>") {
		t.Error("a withdrawn sticky also reads as changed")
	}
}

// A build given no revisions draws the active view and nothing else: the board
// says what the team has agreed today, and a retired rule is not part of that.
func TestABoardWithoutADiffPutsNothingBack(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.resetGeneratedDirs(); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"),
		"rules:\n  - id: R-01\n    name: still spec\n  - id: R-02\n    name: no longer spec\n    status: retired\n")

	if _, _, _, err := b.buildMappings(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(b.OutDir, "mapping", "checkout.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "no longer spec") {
		t.Error("a board built without revisions shows a retired rule")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-03/example/EX-10
// The entry's colour comes from its lines, because its lines now follow the
// decision too. Nothing is painted on top of them.
func TestAWithdrawnEntryReadsRedFromItsOwnLines(t *testing.T) {
	withdrawn := ruleChange("R-01", diff.BecameWithdrawn)
	withdrawn.Lines = []diff.Line{{Op: diff.OpDel, Field: diff.Field{Value: "the statement that stops holding"}}}
	page := renderedDiff(t, &diff.Result{Base: "abc1234", Changes: []diff.Change{withdrawn}, Withdrawn: 1})

	if !strings.Contains(page, "diff-del") {
		t.Error("the withdrawn statement is not drawn as a removal")
	}
	if strings.Contains(page, "entry-withdrawn") || strings.Contains(page, "own-text") {
		t.Error("the entry is painted over its lines rather than read from them")
	}
}

func renderedBoard(t *testing.T, b *Builder) string {
	t.Helper()
	if _, _, _, err := b.buildMappings(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(b.OutDir, "mapping", "checkout.html"))
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-09/example/EX-01
// What changed keeps its weight and what did not steps back, so the board says
// where the change sits before a reader has found a single mark.
func TestADiffBoardFadesWhatDidNotChange(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.resetGeneratedDirs(); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"), "rules:\n  - id: R-01\n    name: changed\n    examples:\n      - id: EX-01\n        name: untouched example\n  - id: R-02\n    name: untouched\nquestions:\n  - id: Q-01\n    text: untouched question\n")
	b.diffByURI = map[string]diff.Became{"livt://mapping/checkout/rule/R-01": diff.BecameChanged}

	page := renderedBoard(t, &b)

	if strings.Contains(page, `id="rule-R-01" class="rule-card relative unchanged`) {
		t.Error("the changed rule is faded with the stickies that did not change")
	}
	for _, want := range []string{
		`id="rule-R-02" class="rule-card relative unchanged`,
		`class="example-card relative unchanged`,
		`class="question-card relative unchanged`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("an unchanged sticky is not faded: no %q", want)
		}
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-09/example/EX-02
// Fading is something said about a diff. A board built without one has nothing
// to step back from, so every sticky keeps its weight.
func TestABoardWithoutADiffFadesNothing(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.resetGeneratedDirs(); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"), "rules:\n  - id: R-01\n    name: a rule\n")

	page := renderedBoard(t, &b)

	if strings.Contains(page, "relative unchanged") || strings.Contains(page, `class="unchanged `) {
		t.Error("a board built without a diff fades a sticky")
	}
}

func exampleChange(ruleID, exampleID string, became diff.Became) diff.Change {
	u := "livt://mapping/checkout/rule/" + ruleID + "/example/" + exampleID
	return diff.Change{
		URI:    u,
		Kind:   uri.KindExample,
		Parent: "livt://mapping/checkout",
		Title:  ruleID + " " + exampleID,
		Became: became,
		Lines:  []diff.Line{{Op: diff.OpAdd, Field: diff.Field{Value: "an example"}}},
		Page:   "mapping/checkout.html#" + uri.ExampleAnchor(ruleID, exampleID),
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-03/example/EX-09
// A rewording reads as the sticky it was beside the sticky it became, and only
// the words that moved are picked out in either.
func TestBuildDiffSetsAChangedStickyBesideWhatItWas(t *testing.T) {
	changed := ruleChange("R-01", diff.BecameChanged)
	changed.Lines = []diff.Line{
		{Op: diff.OpDel, Field: diff.Field{Value: "pay by card"}, Parts: []diff.Part{{Text: "pay by "}, {Changed: true, Text: "card"}}},
		{Op: diff.OpAdd, Field: diff.Field{Value: "pay by invoice"}, Parts: []diff.Part{{Text: "pay by "}, {Changed: true, Text: "invoice"}}},
	}
	page := renderedDiff(t, &diff.Result{Base: "abc1234", Changes: []diff.Change{changed}, Changed: 1})

	before, after, ok := strings.Cut(page[strings.Index(page, `class="diff-before`):], `class="diff-after`)
	if !ok {
		t.Fatal("the item has no before and after side by side")
	}
	if !strings.Contains(before, `<span class="moved">card</span>`) || strings.Contains(before, "invoice") {
		t.Error("the before side does not read the old wording with the moved words picked out")
	}
	if !strings.Contains(after, `<span class="moved">invoice</span>`) {
		t.Error("the after side does not read the new wording with the moved words picked out")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-08/example/EX-02
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-08/example/EX-05
// An example is no row of its own: it is read under its rule. It still lands
// where a link to it points and says what became of it, so the list misses
// none of the URIs the diff counts.
func TestBuildDiffReadsAnExampleUnderItsRule(t *testing.T) {
	page := renderedDiff(t, &diff.Result{
		Base:    "abc1234",
		Changes: []diff.Change{ruleChange("R-01", diff.BecameAdded), exampleChange("R-01", "EX-01", diff.BecameAdded)},
		Added:   2,
	})

	if strings.Contains(page, `href="#mapping/checkout/rule/R-01/example/EX-01"`) {
		t.Error("the example has a row of its own in the list")
	}
	if !strings.Contains(page, `id="mapping/checkout/rule/R-01/example/EX-01"`) {
		t.Error("a link to the example has nowhere to land")
	}
	if !strings.Contains(page, `>livt://mapping/checkout/rule/R-01/example/EX-01&nbsp;<svg`) {
		t.Error("the example does not carry its own URI")
	}
	if got := strings.Count(page, `data-item="`); got != 1 {
		t.Errorf("%d items, want the rule and its example as one", got)
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-08/example/EX-03
// The rule stood still and only its example moved: the rule heads the item in
// its own words, with no mark, and the same on both sides.
func TestBuildDiffHeadsAnExampleWithTheRuleThatStoodStill(t *testing.T) {
	rule := diff.Entry{Title: "R-01", Fields: []diff.Field{{Value: "the rule as it stands"}}}
	page := renderedDiff(t, &diff.Result{
		Base:    "abc1234",
		Changes: []diff.Change{exampleChange("R-01", "EX-01", diff.BecameAdded)},
		Context: map[string]diff.Entry{"livt://mapping/checkout/rule/R-01": rule},
		Added:   1,
	})

	if got := strings.Count(page, "the rule as it stands"); got < 2 {
		t.Errorf("the unchanged rule is read %d times, want it on both sides", got)
	}
	nav := page[strings.Index(page, `href="#mapping/checkout/rule/R-01"`):]
	nav = nav[:strings.Index(nav, "</a>")]
	if strings.Contains(nav, "Added") || strings.Contains(nav, "Changed") {
		t.Error("the rule that stood still is marked as though it had changed")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-08/example/EX-04
// The mapping in the list is a heading. Its own change — its name, the terms it
// draws on — is one more item under it, named for what it holds.
func TestBuildDiffListsAMappingsOwnChangeUnderIt(t *testing.T) {
	own := diff.Change{
		URI: "livt://mapping/checkout", Kind: uri.KindMapping, Title: "Checkout", Became: diff.BecameAdded,
		Lines: []diff.Line{{Op: diff.OpAdd, Field: diff.Field{Label: "ubiquitous", Value: "order"}}},
		Page:  "mapping/checkout.html",
	}
	page := renderedDiff(t, &diff.Result{Base: "abc1234", Changes: []diff.Change{own, ruleChange("R-01", diff.BecameAdded)}, Added: 2})

	if !strings.Contains(page, `href="#mapping/checkout"`) {
		t.Error("the mapping's own change is not an item in the list")
	}
	if !strings.Contains(page, "Name and ubiquitous language") {
		t.Error("the mapping's own change is not named for what it holds")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-08/example/EX-06
// A mapping added or withdrawn with neither a name nor terms has nothing of its
// own to compare. Its heading says what became of it; an item under it would be
// an empty pair, and the first one a reviewer lands on.
func TestBuildDiffListsNoItemForAMappingWithNothingOfItsOwn(t *testing.T) {
	for became, label := range map[diff.Became]string{diff.BecameAdded: "Added", diff.BecameWithdrawn: "Withdrawn"} {
		t.Run(string(became), func(t *testing.T) {
			own := diff.Change{URI: "livt://mapping/checkout", Kind: uri.KindMapping, Title: "Checkout", Became: became, Page: "mapping/checkout.html"}
			rule := ruleChange("R-01", became)
			page := renderedDiff(t, &diff.Result{Base: "abc1234", Changes: []diff.Change{own, rule}})

			if strings.Contains(page, `data-item="mapping/checkout"`) || strings.Contains(page, "Name and ubiquitous language") {
				t.Error("a mapping with nothing of its own is listed as an item")
			}
			if !strings.Contains(page, `data-item="mapping/checkout/rule/R-01"`) {
				t.Error("the mapping's rule is not listed")
			}
			heading := `<span class="flex-1 min-w-0 truncate font-medium">Checkout</span>`
			at := strings.Index(page, heading)
			if at < 0 || !strings.Contains(page[at:min(len(page), at+len(heading)+200)], ">"+label+"<") {
				t.Error("the mapping's heading does not say what became of it")
			}
		})
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-09/example/EX-03
// A board nothing on which changed keeps every sticky. Faded all over, it would
// point at nothing, and read as though the whole board were being withdrawn.
func TestADiffBoardWithNothingChangedFadesNothing(t *testing.T) {
	b := emptyDirsBuilder(t)
	if err := b.resetGeneratedDirs(); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"), "rules:\n  - id: R-01\n    name: a rule\n")
	b.diffByURI = map[string]diff.Became{"livt://mapping/checkout-v2/rule/R-01": diff.BecameChanged}

	page := renderedBoard(t, &b)

	if strings.Contains(page, "relative unchanged") || strings.Contains(page, `class="unchanged `) {
		t.Error("a board nothing on which changed is faded")
	}
}

// renderedReview is the diff page of a build reviewed in a pull request.
func renderedReview(t *testing.T, pullRequest string, result *diff.Result) string {
	t.Helper()
	b := emptyDirsBuilder(t)
	b.PullRequest = pullRequest
	b.diffResult = result
	if err := b.buildDiff(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(b.OutDir, diffPage))
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// fileAnchor is how GitHub's Files changed addresses a file: the SHA-256 of its path.
func fileAnchor(path string) string {
	sum := sha256.Sum256([]byte(path))
	return "diff-" + hex.EncodeToString(sum[:])
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-10/example/EX-01
// A change the head holds opens its own line in the pull request, on the head's
// side, where GitHub takes the review comment.
func TestBuildDiffLinksAChangeToItsLineInThePullRequest(t *testing.T) {
	const path = "discoveries/example-mappings/checkout.yaml"
	added := ruleChange("R-01", diff.BecameAdded)
	added.Path, added.Line = path, 3
	page := renderedReview(t, "https://github.com/acme/repo/pull/7", &diff.Result{Base: "abc1234", Changes: []diff.Change{added}, Added: 1})

	want := `href="https://github.com/acme/repo/pull/7/files#` + fileAnchor(path) + `R3"`
	if !strings.Contains(page, want) {
		t.Errorf("the change does not open its line in the pull request: no %s", want)
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-10/example/EX-02
// Gone from the file, a change has no line on the head: it opens where the base
// had it, from the before side, which is where it is still drawn.
func TestBuildDiffLinksAChangeGoneFromItsFileToTheBase(t *testing.T) {
	const path = "discoveries/example-mappings/checkout.yaml"
	gone := ruleChange("R-01", diff.BecameWithdrawn)
	gone.Lines = []diff.Line{{Op: diff.OpDel, Field: diff.Field{Value: "a rule"}}}
	gone.Path, gone.Line, gone.InBase = path, 3, true
	page := renderedReview(t, "https://github.com/acme/repo/pull/7", &diff.Result{Base: "abc1234", Changes: []diff.Change{gone}, Withdrawn: 1})

	before, _, _ := strings.Cut(page[strings.Index(page, `class="diff-before`):], `class="diff-after`)
	if !strings.Contains(before, fileAnchor(path)+`L3"`) {
		t.Error("the change gone from its file does not open the base's line from the before side")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-10/example/EX-03
// With no pull request there is nowhere to comment, so nothing offers to.
func TestBuildDiffWithoutAPullRequestOffersNoComment(t *testing.T) {
	added := ruleChange("R-01", diff.BecameAdded)
	added.Path, added.Line = "discoveries/example-mappings/checkout.yaml", 3
	page := renderedReview(t, "", &diff.Result{Base: "abc1234", Changes: []diff.Change{added}, Added: 1})

	if strings.Contains(page, "/files#diff-") || strings.Contains(page, "Comment on GitHub") {
		t.Error("a diff built without a pull request offers a comment")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-10/example/EX-04
// The link stays in the tab: the reviewer came from the pull request there, and
// going back returns to the change, which the fragment keeps.
func TestBuildDiffOpensThePullRequestInTheSameTab(t *testing.T) {
	added := ruleChange("R-01", diff.BecameAdded)
	added.Path, added.Line = "discoveries/example-mappings/checkout.yaml", 3
	page := renderedReview(t, "https://github.com/acme/repo/pull/7", &diff.Result{Base: "abc1234", Changes: []diff.Change{added}, Added: 1})

	link := page[strings.Index(page, `href="https://github.com/acme/repo/pull/7/files`):]
	link = link[:strings.Index(link, ">")]
	if strings.Contains(link, "target=") {
		t.Errorf("the comment link opens elsewhere than the tab: %s", link)
	}
}

// A field whose value is a URL reads as the link it is, as on the story's own
// page, and still marks the words of it that moved.
func TestBuildDiffLinksAURLValue(t *testing.T) {
	changed := ruleChange("R-01", diff.BecameChanged)
	changed.Lines = []diff.Line{
		{Op: diff.OpAdd, Field: diff.Field{Label: "issues", Value: "https://github.com/o/r/issues/1"}},
		{Op: diff.OpDel, Field: diff.Field{Label: "pr", Value: "https://github.com/o/r/pull/1"}, Parts: []diff.Part{{Text: "https://github.com/o/r/pull/"}, {Changed: true, Text: "1"}}},
		{Op: diff.OpAdd, Field: diff.Field{Label: "pr", Value: "https://github.com/o/r/pull/2"}, Parts: []diff.Part{{Text: "https://github.com/o/r/pull/"}, {Changed: true, Text: "2"}}},
	}
	page := renderedDiff(t, &diff.Result{Base: "abc1234", Changes: []diff.Change{changed}, Changed: 1})

	if !strings.Contains(page, `issues: <a href="https://github.com/o/r/issues/1"`) {
		t.Error("a URL value is not a link")
	}
	if !strings.Contains(page, `href="https://github.com/o/r/pull/2" class="text-blue-800 underline underline-offset-2 hover:text-blue-900">https://github.com/o/r/pull/<span class="moved">2</span> <span aria-hidden="true">&#8599;</span></a>`) {
		t.Error("a reworded URL loses its link or its moved part")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-02/example/EX-03
// A kind with no group is left off the page without a word, and one with no
// tone has no sticky to be drawn on. A domain rule is defined in the
// implementation and not in the livt repository, so it is never compared.
func TestTheDiffPageHasAPlaceForEveryKind(t *testing.T) {
	groups := make(map[uri.Kind]bool)
	for _, g := range diffGroups {
		groups[g.kind] = true
	}
	for _, shape := range uri.Shapes {
		if shape.Template == "livt://domain-rule/{domain_rule_key}" {
			continue
		}
		if !groups[diffKindGroup[shape.Kind]] {
			t.Errorf("a changed %s is under no group of the list", shape.Kind)
		}
		if diffTone[shape.Kind] == "" {
			t.Errorf("a changed %s has no colour of its own", shape.Kind)
		}
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-03
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-06
func TestTheDesignRulesPageMarksWhatChangedAndCountsWhatWent(t *testing.T) {
	b := emptyDirsBuilder(t)
	b.DesignRulesDir = t.TempDir()
	if err := os.WriteFile(filepath.Join(b.DesignRulesDir, "confirm.yaml"), []byte("interfaces: [gui]\nname: Confirm\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	kept, gone := uri.DesignRule("confirm"), uri.DesignRule("gone")
	b.diffResult = &diff.Result{Changes: []diff.Change{
		{URI: kept, Kind: uri.KindDesignRule, Became: diff.BecameChanged, Page: "design-rules.html#confirm"},
		{URI: gone, Kind: uri.KindDesignRule, Became: diff.BecameWithdrawn},
	}}
	b.diffByURI = map[string]diff.Became{kept: diff.BecameChanged, gone: diff.BecameWithdrawn}
	if err := b.buildDesignRules(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(b.OutDir, uri.DesignRulesPage))
	if err != nil {
		t.Fatal(err)
	}
	page := string(out)
	if !strings.Contains(page, `href="diff.html#design-rule/confirm"`) {
		t.Error("the changed rule does not lead to its place in the diff")
	}
	if !strings.Contains(page, `<span class="font-semibold">1</span>`+i18n.Of(b.Lang).Msg("diff.gone")) {
		t.Error("the page does not count the rule that went")
	}
}
