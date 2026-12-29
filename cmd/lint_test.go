package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/builder"
)

// lintRepo holds one definition per path under ubiquitous/, each named 注文.
func lintRepo(t *testing.T, definitions map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for path, definition := range definitions {
		writeTo(t, filepath.Join(root, "ubiquitous", filepath.FromSlash(path)), "---\nname: 注文\ndefinition: "+definition+"\n---\n")
	}
	return root
}

func lintOutput(t *testing.T, root string) string {
	t.Helper()
	var out bytes.Buffer
	if err := lintRepository(&out, root); err != nil {
		t.Fatalf("lint failed: %v", err)
	}
	return out.String()
}

// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-01
func TestLintWarnsAboutADefinitionOverTheLimit(t *testing.T) {
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-01/example/EX-01
	t.Run("one over the limit is named with its file and length", func(t *testing.T) {
		root := lintRepo(t, map[string]string{"order.md": strings.Repeat("字", 251)})
		writeTo(t, filepath.Join(root, "livt.yaml"), "lint:\n  definition_length: 250\n")
		out := lintOutput(t, root)
		if want := "warning: ubiquitous/order.md: the definition of 注文 is 251 characters long, over 250"; !strings.Contains(out, want) {
			t.Errorf("output = %q, want %q in it", out, want)
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-01/example/EX-02
	t.Run("one at the limit is not", func(t *testing.T) {
		root := lintRepo(t, map[string]string{"order.md": strings.Repeat("字", 250)})
		writeTo(t, filepath.Join(root, "livt.yaml"), "lint:\n  definition_length: 250\n")
		out := lintOutput(t, root)
		if strings.Contains(out, "warning") {
			t.Errorf("output = %q, want no warning at the limit", out)
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-01/example/EX-03
	t.Run("terms in a context are checked too", func(t *testing.T) {
		long := strings.Repeat("字", 300)
		out := lintOutput(t, lintRepo(t, map[string]string{"order.md": long, "sales/order.md": long}))
		for _, want := range []string{"ubiquitous/order.md:", "ubiquitous/sales/order.md:"} {
			if !strings.Contains(out, want) {
				t.Errorf("output = %q, want %q in it", out, want)
			}
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-01/example/EX-04
	t.Run("with nothing long it says how many it checked", func(t *testing.T) {
		out := lintOutput(t, lintRepo(t, map[string]string{"order.md": "頼まれたもの。", "sales/order.md": "売れたもの。"}))
		if want := "ok: 2 definition(s) checked, none longer than 200\n"; out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-01/example/EX-05
	t.Run("the explanation in the body has no limit", func(t *testing.T) {
		root := t.TempDir()
		writeTo(t, filepath.Join(root, "ubiquitous", "order.md"), "---\nname: 注文\ndefinition: 頼まれたもの。\n---\n\n"+strings.Repeat("字", 1000)+"\n")
		if out := lintOutput(t, root); strings.Contains(out, "warning") {
			t.Errorf("output = %q, want no warning about an explanation", out)
		}
	})
}

// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-03/example/EX-03
func TestLintCountsTheSameInEitherLanguage(t *testing.T) {
	root := lintRepo(t, map[string]string{"order.md": strings.Repeat("字", 200) + strings.Repeat("a", 200)})
	var outs []string
	for _, lang := range []string{"en", "ja"} {
		writeTo(t, filepath.Join(root, "livt.yaml"), "lang: "+lang+"\n")
		outs = append(outs, lintOutput(t, root))
	}
	if !strings.Contains(outs[0], "300 characters") || outs[0] != outs[1] {
		t.Errorf("outputs = %q, want 300 characters whichever lang is set", outs)
	}
}

// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-04
func TestLintAsksWhyADefinitionIsLong(t *testing.T) {
	out := lintOutput(t, lintRepo(t, map[string]string{"order.md": strings.Repeat("字", 251)}))
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-04/example/EX-01
	t.Run("behaviour goes to a domain rule or an example mapping", func(t *testing.T) {
		for _, want := range []string{"explain behaviour?", "domain rule", "example mapping"} {
			if !strings.Contains(out, want) {
				t.Errorf("output = %q, want %q in it", out, want)
			}
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-04/example/EX-02
	t.Run("another term's explanation goes to that term", func(t *testing.T) {
		for _, want := range []string{"another term already explains?", "link to it"} {
			if !strings.Contains(out, want) {
				t.Errorf("output = %q, want %q in it", out, want)
			}
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-04/example/EX-03
	t.Run("a concept with a role of its own becomes a new term", func(t *testing.T) {
		for _, want := range []string{"not a term yet?", "a role of its own in the product", "define it as a new term, and link to it"} {
			if !strings.Contains(out, want) {
				t.Errorf("output = %q, want %q in it", out, want)
			}
		}
	})
}

// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-07
func TestLintOffersAnExplanationToADefinitionInTheBody(t *testing.T) {
	const offer = "write a short definition"
	long := strings.Repeat("字", 251)
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-07/example/EX-01
	t.Run("a long body with no definition beside it", func(t *testing.T) {
		root := t.TempDir()
		writeTo(t, filepath.Join(root, "ubiquitous", "order.md"), "---\nname: 注文\n---\n\n"+long+"\n")
		out := lintOutput(t, root)
		for _, want := range []string{"the definition of 注文 is 251 characters long, over 200", offer} {
			if !strings.Contains(out, want) {
				t.Errorf("output = %q, want %q in it", out, want)
			}
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-07/example/EX-02
	t.Run("a long definition in the frontmatter", func(t *testing.T) {
		if out := lintOutput(t, lintRepo(t, map[string]string{"order.md": long})); strings.Contains(out, offer) {
			t.Errorf("output = %q, want no offer where the definition is already apart", out)
		}
	})
}

// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-05
func TestLintTreatsLengthAsAPromptNotAnError(t *testing.T) {
	root := lintRepo(t, map[string]string{"order.md": strings.Repeat("字", 251)})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-05/example/EX-01
	t.Run("a warning is not a failure", func(t *testing.T) {
		var out bytes.Buffer
		if err := lintRepository(&out, root); err != nil || !strings.Contains(out.String(), "warning") {
			t.Errorf("err = %v, output = %q, want a warning and no error", err, out.String())
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-05/example/EX-02
	t.Run("the site is built as before", func(t *testing.T) {
		b := &builder.Builder{UbiquitousDir: filepath.Join(root, "ubiquitous"), OutDir: t.TempDir()}
		if err := b.Build(); err != nil {
			t.Errorf("build failed on a long definition: %v", err)
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-05/example/EX-03
	t.Run("a file that cannot be read is", func(t *testing.T) {
		broken := t.TempDir()
		writeTo(t, filepath.Join(broken, "ubiquitous", "order.md"), "---\nname: [注文\n---\n\n頼まれたもの。\n")
		if err := lintRepository(&bytes.Buffer{}, broken); err == nil {
			t.Error("lint passed a term it could not read")
		}
	})
}

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-12
func TestLintWarnsAboutWhatADesignRuleLeavesOut(t *testing.T) {
	root := t.TempDir()
	for file, content := range map[string]string{
		"nowhere.yaml":  "name: どこで守るか書いていない\n",
		"unnamed.yaml":  "interfaces: [gui]\npurpose: 名前がない\n",
		"in-order.yaml": "interfaces: [gui, mcp]\nname: そろっている\n",
	} {
		writeTo(t, filepath.Join(root, "design-rules", file), content)
	}

	out := lintOutput(t, root)
	for _, want := range []string{
		"warning: design-rules/nowhere.yaml: the design rule has no interface",
		"warning: design-rules/unnamed.yaml: the design rule has no name",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output = %q, want %q in it", out, want)
		}
	}
	if strings.Contains(out, "in-order") {
		t.Errorf("output = %q, want nothing about a rule that is in order", out)
	}
}

// A canvas may be written before its opportunity.
func TestLintSaysNothingAboutACanvasWithNoOpportunity(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "discoveries", "opportunity-canvases")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "demo.yaml"), []byte("canvas:\n  problems:\n    - 共通理解が失われる\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := lintRepository(&out, root); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "warning") {
		t.Errorf("lint warns about a canvas with no opportunity: %s", out.String())
	}
}

func TestLintSaysNothingAboutDesignRulesWhereThereAreNone(t *testing.T) {
	out := lintOutput(t, lintRepo(t, map[string]string{"order.md": "頼まれたもの。"}))
	if strings.Contains(out, "design rule") {
		t.Errorf("output = %q, want no word about design rules", out)
	}
}
