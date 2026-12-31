package builder

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/i18n"
)

// diffSite is a site built with the diff between a commit and what was written over
// it: a rule reworded, one retired, one deleted, an example added, a canvas and a
// story map changed, and a mapping with no story.
func diffSite(t *testing.T) Builder {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	root := t.TempDir()
	t.Chdir(root)
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	b := Builder{
		OpportunitiesDir: "opportunities", CanvasesDir: "canvases", MappingsDir: "mappings", StoriesDir: "stories",
		USMDir: "usm", UbiquitousDir: "ubiquitous", DesignRulesDir: "design-rules", AutomationsDir: "automations",
		OutDir: filepath.Join(t.TempDir(), "dist"),
	}
	writeFile(t, "opportunities/shopping.md", "---\nname: Shopping\n---\n\nSee [the map](livt://story-map/shopping) and [](livt://opportunity-canvas/shopping).\n")
	writeFile(t, "canvases/shopping.yaml", "ubiquitous: [order]\n"+demoCanvasYAML)
	writeFile(t, "stories/checkout.md", "---\nname: Check out\n---\n\nAs a buyer\n")
	writeFile(t, "ubiquitous/order.md", "---\nname: Order\n---\n\nA promise. See [](livt://mapping/checkout/rule/R-01) and [](livt://mapping/loose/rule/R-01).\n")
	writeFile(t, "design-rules/lists-narrow.yaml", "interfaces: [gui]\nname: Lists narrow\n")
	writeFile(t, "usm/shopping.yaml", storyMapYAML("Shop online", "checkout"))
	writeFile(t, "mappings/loose.yaml", "name: No story\nrules:\n  - id: R-01\n    name: loose rule\n    design_rules: [lists-narrow]\n")
	writeFile(t, "mappings/checkout.yaml", `rules:
  - id: R-01
    name: first wording
    examples:
      - id: EX-01
        name: stands still
  - id: R-02
    name: no longer spec
  - id: R-03
    name: closed long ago
    status: retired
  - id: R-04
    name: deleted outright
  - id: R-05
    name: untouched
    examples:
      - id: EX-01
        name: stands still too
questions:
  - id: Q-01
    text: still open
`)
	git("init")
	git("config", "user.email", "t@example.com")
	git("config", "user.name", "t")
	git("add", ".")
	git("commit", "-m", "spec")

	writeFile(t, "canvases/shopping.yaml", "ubiquitous: [order]\n"+strings.Replace(demoCanvasYAML, "余暇で開発", "一週間", 1))
	writeFile(t, "usm/shopping.yaml", storyMapYAML("Shop anywhere", "checkout"))
	writeFile(t, "mappings/loose.yaml", "name: No story\nrules:\n  - id: R-01\n    name: loose rule, reworded\n    design_rules: [lists-narrow]\n")
	writeFile(t, "mappings/checkout.yaml", `ubiquitous: [order]
rules:
  - id: R-01
    name: second wording
    examples:
      - id: EX-01
        name: stands still
      - id: EX-02
        name: added
  - id: R-02
    name: no longer spec
    status: retired
  - id: R-03
    name: closed long ago
    status: retired
  - id: R-05
    name: untouched
    examples:
      - id: EX-01
        name: stands still too
questions:
  - id: Q-01
    text: still open
`)
	b.Diff = &diff.Range{Base: "HEAD"}
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	return b
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-13
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-13/example/EX-01
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-13/example/EX-02
func TestADiffSiteHasNoBoards(t *testing.T) {
	b := diffSite(t)

	for _, page := range []string{
		"board/shopping.html", sharedBoard, "story-map/shopping.html", "opportunity-canvas/shopping.html", "mapping/loose.html",
	} {
		if _, err := os.Stat(filepath.Join(b.OutDir, page)); !os.IsNotExist(err) {
			t.Errorf("%s was written (stat error: %v)", page, err)
		}
	}
	if top := readPage(t, b, "index.html"); !strings.Contains(top, `content="0; url=`+diffPage+`"`) {
		t.Error("the top page does not lead to the diff")
	}
	if menu := readPage(t, b, "stories.html"); strings.Contains(menu, i18n.Of(i18n.Default).Msg("nav.boards")) {
		t.Error("the side menu lists boards")
	}
	found := readPage(t, b, searchPage)
	if strings.Contains(found, `"kind":"board"`) || strings.Contains(found, "loose rule") {
		t.Error("the search finds what the site shows nowhere")
	}
	if !strings.Contains(found, `"url":"story/checkout.html#rule-R-01"`) {
		t.Error("the search does not lead to a rule in its story's list")
	}
}

var internalLink = regexp.MustCompile(` href="([^"#:]*)(#[^"]*)?"`)

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-13/example/EX-03
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-13/example/EX-04
// Every link of every page is walked, so that nothing leads to where a board was.
func TestNoLinkOfADiffSiteLeadsNowhere(t *testing.T) {
	b := diffSite(t)

	walked := 0
	err := filepath.WalkDir(b.OutDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".html" {
			return err
		}
		page, _ := filepath.Rel(b.OutDir, path)
		for _, m := range internalLink.FindAllStringSubmatch(readPage(t, b, page), -1) {
			to, anchor := page, strings.TrimPrefix(m[2], "#")
			if m[1] != "" {
				to = filepath.Join(filepath.Dir(page), strings.SplitN(m[1], "?", 2)[0])
			}
			walked++
			if _, err := os.Stat(filepath.Join(b.OutDir, to)); err != nil {
				t.Errorf("%s links to %s, which is not there", page, to)
				continue
			}
			to, anchor = follow(t, b, to, anchor)
			if anchor != "" && !strings.Contains(readPage(t, b, to), ` id="`+anchor+`"`) {
				t.Errorf("%s links to %s#%s, which is not there", page, to, anchor)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if walked == 0 {
		t.Fatal("no link was walked")
	}

	page := readPage(t, b, diffPage)
	if !strings.Contains(page, `href="story/checkout.html#rule-R-01"`) {
		t.Error("a changed rule does not lead to its story's list")
	}
	for _, u := range []string{"livt://story-map/shopping", "livt://opportunity-canvas/shopping", "livt://mapping/loose/rule/R-01"} {
		if !strings.Contains(page, `<span class="mt-1 block text-sm font-mono text-gray-500 break-all">`+u+`</span>`) {
			t.Errorf("%s is not named as text", u)
		}
	}
	if opportunity := readPage(t, b, "opportunity/shopping.html"); !strings.Contains(opportunity, "Shop anywhere") || !strings.Contains(opportunity, "See the map and Shopping.") {
		t.Error("the opportunity's page does not name its story map and canvas as text")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-03
// livt:automates livt://mapping/review-diff-between-revisions/rule/R-05/example/EX-05
// The way into the diff is the thing that changed, and what left in this range goes
// back among what stayed. A rule closed before it is no business of this diff.
func TestAStorysListMarksWhatChangedAndPutsBackWhatLeft(t *testing.T) {
	page := readPage(t, diffSite(t), "story/checkout.html")

	for _, at := range []string{"", "/rule/R-01", "/rule/R-01/example/EX-02", "/rule/R-02", "/rule/R-04"} {
		if !strings.Contains(page, `href="../diff.html#mapping/checkout`+at+`"`) {
			t.Errorf("livt://mapping/checkout%s does not lead into the diff", at)
		}
	}
	for _, at := range []string{"/rule/R-01/example/EX-01", "/rule/R-05", "/question/Q-01"} {
		if strings.Contains(page, "diff.html#mapping/checkout"+at+`"`) {
			t.Errorf("livt://mapping/checkout%s is marked though it did not change", at)
		}
	}
	for _, want := range []string{"no longer spec", "deleted outright"} {
		if !strings.Contains(page, want) {
			t.Errorf("the list does not put back %q", want)
		}
	}
	if strings.Contains(page, "closed long ago") {
		t.Error("a rule closed before this range was put back")
	}
	// Retiring a rule is a modified record, and still one word: withdrawn.
	if got := strings.Count(page, ">Withdrawn</a>"); got != 2 {
		t.Errorf("%d rules read as withdrawn, want the two this range lost", got)
	}
	// A mark folded away would be found by nobody.
	if got := strings.Count(page, "data-foldable data-open"); got != 1 {
		t.Errorf("%d rules start unfolded, want the one with a changed example", got)
	}
}

// A link that led to a sticky on a board leads into this list, so what it opens is
// framed here as it was there.
func TestAStickyOpenedInAStorysListIsFramed(t *testing.T) {
	page := readPage(t, diffSite(t), "story/checkout.html")
	if !strings.Contains(page, ".opened-by-url:target {") {
		t.Error("the page has no frame for what its URL opens")
	}
	for _, id := range []string{`id="rule-R-01" class="rule-card`, `id="rule-R-01-example-EX-01" class="example-card`, `id="question-Q-01" class="question-card`} {
		if !strings.Contains(page, id+" opened-by-url ") {
			t.Errorf("no frame for %s", id)
		}
	}
}

// A build given no revisions says what the team has agreed today and nothing else.
func TestAStorysListCarriesNothingOfADiffWithoutOne(t *testing.T) {
	b := emptyDirsBuilder(t)
	writeFile(t, filepath.Join(b.StoriesDir, "checkout.md"), "---\nname: Check out\n---\n")
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"),
		"rules:\n  - id: R-01\n    name: still spec\n  - id: R-02\n    name: no longer spec\n    status: retired\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{readPage(t, b, "story/checkout.html"), readFrame(t, b, "mapping/checkout.html")} {
		if strings.Contains(page, diffPage) || strings.Contains(page, "no longer spec") {
			t.Error("a build given no revisions shows a diff's mark or a retired rule")
		}
	}
}
