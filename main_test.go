package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Run as a reader runs it, from a directory that holds no livt repository.
func TestHelpGlossaryIsBuiltIntoTheBinary(t *testing.T) {
	livt := filepath.Join(t.TempDir(), "livt")
	if out, err := exec.Command("go", "build", "-o", livt, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for locale, want := range map[string][]string{
		"ja_JP.UTF-8": {"## 仮ルール (bdd/provisional-rule)", "- 仮ルールは、自動化の対象に数えない"},
		"en_US.UTF-8": {"## Provisional rule (bdd/provisional-rule)"},
	} {
		cmd := exec.Command(livt, "help", "glossary")
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), "LC_ALL="+locale)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("livt help glossary in %s: %v\n%s", locale, err, out)
		}
		for _, w := range want {
			if !strings.Contains(string(out), w) {
				t.Errorf("glossary in %s lacks %q:\n%s", locale, w, out)
			}
		}
		if strings.Contains(string(out), "livt://") {
			t.Errorf("glossary in %s holds a livt URI, which would name a term of the reader's product:\n%s", locale, out)
		}
	}
}
