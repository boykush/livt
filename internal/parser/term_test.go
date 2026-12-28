package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/boykush/livt/internal/domain"
)

// writeTerm creates ubiquitous/{ctx}/{key}.md, or ubiquitous/{key}.md when ctx
// is empty.
func writeTerm(t *testing.T, dir, ctx, key, name string) {
	t.Helper()
	if ctx != "" {
		if err := os.MkdirAll(filepath.Join(dir, ctx), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	data := []byte("---\nname: " + name + "\ndefinition: |\n  Definition of " + name + ".\n---\n")
	if err := os.WriteFile(filepath.Join(dir, ctx, key+".md"), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseTermReadsNameAndDefinition(t *testing.T) {
	dir := t.TempDir()
	data := []byte("---\nname: Story Map\ndefinition: |\n  A board to overview activities, steps, and stories.\n---\n")
	if err := os.WriteFile(filepath.Join(dir, "story-map.md"), data, 0o644); err != nil {
		t.Fatal(err)
	}

	term, err := ParseTerm(dir, "story-map")
	if err != nil {
		t.Fatal(err)
	}

	if term.Key != "story-map" {
		t.Fatalf("got key %q, want story-map", term.Key)
	}
	if term.Ctx != "" {
		t.Fatalf("got ctx %q, want a term at the root to hold across contexts", term.Ctx)
	}
	if term.Name != "Story Map" {
		t.Fatalf("got name %q", term.Name)
	}
	if term.Definition != "A board to overview activities, steps, and stories." {
		t.Fatalf("got definition %q", term.Definition)
	}
	if term.Explanation != "" {
		t.Fatalf("got explanation %q, want none", term.Explanation)
	}
}

// livt:automates livt://mapping/read-each-term-on-its-own-page/rule/R-05/example/EX-02
// The body is the explanation beside a definition, and the definition without one.
func TestParseTermReadsTheBodyAsTheDefinitionOnlyWithoutOne(t *testing.T) {
	dir := t.TempDir()
	for key, content := range map[string]string{
		"both":      "---\nname: 注文\ndefinition: 頼まれたもの。\n---\n\n頼まれてから届くまでの話。\n",
		"body-only": "---\nname: 注文\n---\n\n頼まれてから届くまでの話。\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, key+".md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for key, want := range map[string]domain.Term{
		"both":      {Definition: "頼まれたもの。", Explanation: "頼まれてから届くまでの話。"},
		"body-only": {Definition: "頼まれてから届くまでの話。", DefinitionInBody: true},
	} {
		want.Key, want.Name = key, "注文"
		term, err := ParseTerm(dir, key)
		if err != nil {
			t.Fatal(err)
		}
		if *term != want {
			t.Errorf("term = %+v, want %+v", *term, want)
		}
	}
}

// livt:automates livt://mapping/scope-terms-by-context/rule/R-01/example/EX-01
// The directory holding the file is the context, so a term under one reads as
// scoped to it.
func TestParseTermTakesContextFromItsDirectory(t *testing.T) {
	dir := t.TempDir()
	writeTerm(t, dir, "billing", "invoice", "請求書")

	term, err := ParseTerm(dir, "billing/invoice")
	if err != nil {
		t.Fatal(err)
	}
	if term.Ctx != "billing" || term.Key != "invoice" {
		t.Fatalf("got (%q, %q), want (billing, invoice)", term.Ctx, term.Key)
	}
	if term.Name != "請求書" {
		t.Fatalf("got name %q", term.Name)
	}
}

// livt:automates livt://mapping/scope-terms-by-context/rule/R-01/example/EX-03
// The same key at the root and under a context are two terms, and the
// filesystem is what keeps them apart. Resolving one must never hand back the
// other.
func TestSameKeyAtRootAndUnderContextAreDistinctTerms(t *testing.T) {
	dir := t.TempDir()
	writeTerm(t, dir, "", "invoice", "共通の請求書")
	writeTerm(t, dir, "billing", "invoice", "請求コンテキストの請求書")

	shared, err := ParseTerm(dir, "invoice")
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := ParseTerm(dir, "billing/invoice")
	if err != nil {
		t.Fatal(err)
	}

	if shared.Name == scoped.Name {
		t.Fatalf("both resolved to %q; the context is part of what identifies a term", shared.Name)
	}
	if shared.Ctx != "" || scoped.Ctx != "billing" {
		t.Fatalf("got contexts (%q, %q), want (\"\", billing)", shared.Ctx, scoped.Ctx)
	}
}

// A reference is externally supplied — it arrives from a board, an MCP client,
// or a CLI argument — so it must not be able to walk out of the ubiquitous
// directory or nest a context inside another.
func TestParseTermRejectsReferencesThatEscapeTheDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "secret.md"), []byte("---\nname: secret\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, ref := range []string{"../secret", "billing/../secret", "a/b/c", "billing/", "/invoice", ""} {
		if _, err := ParseTerm(dir, ref); err == nil {
			t.Errorf("ParseTerm(%q) succeeded, want a rejected reference", ref)
		}
	}
}

func TestParseAllTermsReturnsEveryFile(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"story", "discovery"} {
		writeTerm(t, dir, "", key, key)
	}

	terms, err := ParseAllTerms(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(terms) != 2 {
		t.Fatalf("got %d terms, want 2", len(terms))
	}
}

// The context-free terms come first, then each context's, so a build renders the
// table in the order the filesystem lays it out rather than an incidental one.
func TestParseAllTermsWalksContextDirectories(t *testing.T) {
	dir := t.TempDir()
	writeTerm(t, dir, "", "story", "ストーリー")
	writeTerm(t, dir, "shipping", "invoice", "出荷の請求書")
	writeTerm(t, dir, "billing", "invoice", "請求の請求書")

	terms, err := ParseAllTerms(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(terms) != 3 {
		t.Fatalf("got %d terms, want 3", len(terms))
	}

	type ref struct{ ctx, key string }
	got := make([]ref, len(terms))
	for i, term := range terms {
		got[i] = ref{term.Ctx, term.Key}
	}
	want := []ref{{"", "story"}, {"billing", "invoice"}, {"shipping", "invoice"}}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("term %d is %v, want %v (full order %v)", i, got[i], want[i], got)
		}
	}
}

// Contexts are one path segment deep, the same depth a term URI carries, so a
// directory nested below one holds no terms the glossary can address.
func TestParseAllTermsIgnoresTermsBelowOneContextLevel(t *testing.T) {
	dir := t.TempDir()
	writeTerm(t, dir, filepath.Join("billing", "deeper"), "invoice", "深すぎる")

	terms, err := ParseAllTerms(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(terms) != 0 {
		t.Fatalf("got %d terms, want none — a context is one level deep", len(terms))
	}
}

func TestParseAllTermsMissingDirIsEmpty(t *testing.T) {
	terms, err := ParseAllTerms(filepath.Join(t.TempDir(), "does-not-exist"))
	if err != nil {
		t.Fatal(err)
	}
	if len(terms) != 0 {
		t.Fatalf("got %d terms, want 0", len(terms))
	}
}
