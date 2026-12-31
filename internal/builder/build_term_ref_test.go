package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/domain"
)

func TestResolveTermCardLinksResolvedTerm(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "story-map.md"), []byte("---\nname: Story Map\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	b := Builder{UbiquitousDir: dir}
	card := b.resolveTermCard("story-map", "../")

	if card.Name != "Story Map" {
		t.Fatalf("got name %q, want Story Map", card.Name)
	}
	if card.Href != "../term/story-map.html" {
		t.Fatalf("got href %q", card.Href)
	}
}

func TestResolveTermCardUnresolvedRendersPlainCard(t *testing.T) {
	b := Builder{UbiquitousDir: t.TempDir()}
	card := b.resolveTermCard("missing", "../")

	if card.Name != "missing" {
		t.Fatalf("got name %q, want the key as fallback", card.Name)
	}
	if card.Href != "" {
		t.Fatalf("expected no href for an unresolved term, got %q", card.Href)
	}
}

// livt:automates livt://mapping/scope-terms-by-context/rule/R-02/example/EX-03
// A board writes "{ctx}/{term-key}" to reach a term scoped to one context,
// and the sticky keeps the context so it says which meaning is being reached
// for.
func TestResolveTermCardResolvesScopedReference(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "billing"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "billing", "invoice.md"), []byte("---\nname: 請求書\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	b := Builder{UbiquitousDir: dir}
	card := b.resolveTermCard("billing/invoice", "../")

	if card.Name != "請求書" {
		t.Fatalf("got name %q, want 請求書", card.Name)
	}
	if card.Ctx != "billing" {
		t.Fatalf("got ctx %q, want billing", card.Ctx)
	}
	if card.Href != "../term/billing/invoice.html" {
		t.Fatalf("got href %q", card.Href)
	}
}

// A bare key names the context-free term, so it must not fall back to a scoped
// one of the same key — that would hand a board the wrong meaning silently.
func TestResolveTermCardBareKeyDoesNotFallBackToAScopedTerm(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "billing"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "billing", "invoice.md"), []byte("---\nname: 請求書\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	b := Builder{UbiquitousDir: dir}
	card := b.resolveTermCard("invoice", "../")

	if card.Href != "" {
		t.Fatalf("a bare key resolved to the scoped term at %q", card.Href)
	}
	if card.Ctx != "" {
		t.Fatalf("got ctx %q, want none for a bare reference", card.Ctx)
	}
}

// A reference arrives from a file the build does not control, so one that walks
// out of the ubiquitous directory degrades to a plain card rather than reading
// whatever it points at.
func TestResolveTermCardRejectsReferenceEscapingTheDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(filepath.Dir(dir), "secret.md"), []byte("---\nname: secret\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	b := Builder{UbiquitousDir: dir}
	card := b.resolveTermCard("../secret", "../")

	if card.Href != "" || card.Name != "../secret" {
		t.Fatalf("got (%q, %q), want the reference rendered as a plain card", card.Name, card.Href)
	}
}

func TestStoryMapViewResolvesReferencedTerms(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "story-map.md"), []byte("---\nname: Story Map\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	b := Builder{UbiquitousDir: dir}
	view := b.toStoryMapView(&domain.StoryMap{Name: "discovery", Ubiquitous: []string{"story-map", "missing"}}, nil)

	if len(view.StoryMap.Ubiquitous) != 2 {
		t.Fatalf("got %d term cards, want 2", len(view.StoryMap.Ubiquitous))
	}
	if view.StoryMap.Ubiquitous[0].Href == "" {
		t.Fatal("expected the resolved term to link to its page")
	}
	if view.StoryMap.Ubiquitous[1].Href != "" {
		t.Fatal("expected the unresolved term to render without a link")
	}
}

// Every board lies in a frame that a reader moves by dragging, and shows its terms
// the same way: one sticky, above what the board itself lays out, with a term the glossary does not hold left without a link.
func TestEveryBoardSharesItsFrameAndItsTermsSticky(t *testing.T) {
	b := outDirsBuilder(t)
	const terms = "ubiquitous:\n  - order\n  - missing\n"
	writeFile(t, filepath.Join(b.UbiquitousDir, "order.md"), "---\nname: 注文\n---\n\n買う約束。\n")
	writeFile(t, filepath.Join(b.OpportunitiesDir, "demo.md"), "---\nname: デモ\n---\n\n一文\n")
	writeFile(t, filepath.Join(b.CanvasesDir, "demo.yaml"), terms+demoCanvasYAML)
	writeFile(t, filepath.Join(b.USMDir, "demo.yaml"), terms+
		"activities:\n  - key: buy\n    name: 買う\n    steps:\n      - key: pay\n        name: 払う\n")
	writeFile(t, filepath.Join(b.MappingsDir, "checkout.yaml"), terms+
		"rules:\n  - id: R-01\n    name: 在庫があれば買える\n    examples: []\nquestions: []\n")
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	for page, body := range map[string]string{
		"opportunity-canvas/demo.html": `<div class="canvas `,
		"story-map/demo.html":          "買う",
		"mapping/checkout.html":        `<div class="board-wall"`,
	} {
		html := readFrame(t, b, page)
		if frame := strings.Index(html, `<div class="board-frame">`); frame < 0 || frame > strings.Index(html, body) {
			t.Errorf("%s: the board is not in a frame", page)
		}
		if to, _ := follow(t, b, page, ""); !strings.Contains(readPage(t, b, to), `root.classList.add("dragging")`) {
			t.Errorf("%s: the board cannot be moved by dragging", page)
		}
		if got := strings.Count(html, `<div class="board-terms `); got != 1 {
			t.Errorf("%s: got %d stickies of terms, want one", page, got)
			continue
		}
		start := strings.Index(html, `<div class="board-terms `)
		if end := strings.Index(html, body); end < start {
			t.Errorf("%s: the terms do not stand above the board", page)
			continue
		}
		sticky := html[start : start+strings.Index(html[start:], "</ul>")]
		if !strings.Contains(sticky, `href="../term/order.html"`) || !strings.Contains(sticky, ">missing</span>") {
			t.Errorf("%s: the sticky does not hold both terms: %s", page, sticky)
		}
		if got := strings.Count(sticky, "<a "); got != 1 {
			t.Errorf("%s: got %d links on the sticky, want only the defined term's", page, got)
		}
	}
}
