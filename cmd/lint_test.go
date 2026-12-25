package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/builder"
)

// lintRepo holds one definition per path under ubiquitous/, each named 注文.
func lintRepo(t *testing.T, definitions map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for path, body := range definitions {
		writeTo(t, filepath.Join(root, "ubiquitous", filepath.FromSlash(path)), "---\nname: 注文\n---\n\n"+body+"\n")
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
		out := lintOutput(t, lintRepo(t, map[string]string{"order.md": strings.Repeat("字", 251)}))
		if want := "warning: ubiquitous/order.md: the definition of 注文 is 251 characters long, over 250"; !strings.Contains(out, want) {
			t.Errorf("output = %q, want %q in it", out, want)
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-01/example/EX-02
	t.Run("one at the limit is not", func(t *testing.T) {
		out := lintOutput(t, lintRepo(t, map[string]string{"order.md": strings.Repeat("字", 250)}))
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
		if want := "ok: 2 definition(s) checked, none longer than 250\n"; out != want {
			t.Errorf("output = %q, want %q", out, want)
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

// livt:automates livt://mapping/write-design-rules-by-interface/rule/R-01/example/EX-03
func TestLintWarnsAboutADesignRuleUnderNoInterface(t *testing.T) {
	root := t.TempDir()
	writeTo(t, filepath.Join(root, "design-rules", "no-color-alone.md"), "---\nname: 色だけに頼らない\n---\n")
	writeTo(t, filepath.Join(root, "design-rules", "gui", "unnamed.md"), "名前のないルール\n")
	writeTo(t, filepath.Join(root, "design-rules", "gui", "no-color-alone.md"), "---\nname: 色だけに頼らない\n---\n")

	out := lintOutput(t, root)
	for _, want := range []string{
		"warning: design-rules/no-color-alone.md: not read as a design rule, because it is under no interface",
		"warning: design-rules/gui/unnamed.md: the design rule has no name",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output = %q, want %q in it", out, want)
		}
	}
	if strings.Contains(out, "design-rules/gui/no-color-alone.md") {
		t.Errorf("output = %q, want nothing about a rule that is in order", out)
	}
}

func TestLintSaysNothingAboutDesignRulesWhereThereAreNone(t *testing.T) {
	out := lintOutput(t, lintRepo(t, map[string]string{"order.md": "頼まれたもの。"}))
	if strings.Contains(out, "design rule") {
		t.Errorf("output = %q, want no word about design rules", out)
	}
}

func TestLintWarnsAboutARuleStandingInForADesignRuleNobodyWrote(t *testing.T) {
	root := t.TempDir()
	writeTo(t, filepath.Join(root, "design-rules", "gui", "no-color-alone.md"), "---\nname: 色だけに頼らない\n---\n")
	writeTo(t, filepath.Join(root, "discoveries", "example-mappings", "show-status.yaml"),
		"rules:\n"+
			"  - id: R-01\n"+
			"    design_rule: gui/no-color-alone\n"+
			"  - id: R-02\n"+
			"    design_rule: gui/no-colour-alone\n"+
			"  - id: R-03\n"+
			"    design_rule: gui/long-gone\n"+
			"    status: retired\n")

	out := lintOutput(t, root)
	if want := "warning: discoveries/example-mappings/show-status.yaml: rule R-02 stands in for the design rule gui/no-colour-alone, which is not written"; !strings.Contains(out, want) {
		t.Errorf("output = %q, want %q in it", out, want)
	}
	for _, quiet := range []string{"rule R-01", "rule R-03"} {
		if strings.Contains(out, quiet) {
			t.Errorf("output = %q, want nothing about %s", out, quiet)
		}
	}
}
