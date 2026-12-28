package main

import (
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
	cmd := exec.Command(livt, "help", "glossary")
	cmd.Dir = t.TempDir()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("livt help glossary: %v\n%s", err, out)
	}
	for _, want := range []string{"## 仮ルール (bdd/provisional-rule)", "- 仮ルールは、自動化の対象に数えない"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("glossary lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(string(out), "livt://") {
		t.Errorf("glossary holds a livt URI, which would name a term of the reader's product:\n%s", out)
	}
}
