// Package glossary holds livt's own glossary in English: one file in en/ for
// each term in ubiquitous/, which is where a term is defined, in Japanese.
package glossary

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/parser"
)

const (
	japaneseDir = "../../ubiquitous"
	englishDir  = "en"
)

// fingerprint is what an English term's `translates:` holds: which wording of
// the Japanese it was translated from.
func fingerprint(term *domain.Term) string {
	sum := sha256.Sum256([]byte(term.Name + "\x00" + term.Definition + "\x00" + term.Explanation))
	return fmt.Sprintf("%x", sum[:6])
}

func termsByFile(t *testing.T, dir string) map[string]*domain.Term {
	t.Helper()
	terms, err := parser.ParseAllTerms(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(terms) == 0 {
		t.Fatalf("no terms in %s", dir)
	}
	byFile := make(map[string]*domain.Term, len(terms))
	for _, term := range terms {
		byFile[filepath.Join(term.Ctx, term.Key+".md")] = term
	}
	return byFile
}

// Nothing here can tell a good translation from a bad one. What it catches is
// the Japanese moving on while the English stays behind.
func TestEnglishFollowsTheJapanese(t *testing.T) {
	japanese, english := termsByFile(t, japaneseDir), termsByFile(t, englishDir)

	for file, term := range japanese {
		want := "translates: " + fingerprint(term)
		translation, ok := english[file]
		if !ok {
			t.Errorf("ubiquitous/%s has no English: write internal/glossary/en/%s with `%s`", file, file, want)
			continue
		}
		if translation.Name == "" || translation.DefinitionInBody {
			t.Errorf("internal/glossary/en/%s needs a name and a definition in its frontmatter", file)
		}
		if (term.Explanation == "") != (translation.Explanation == "") {
			t.Errorf("internal/glossary/en/%s and ubiquitous/%s must both have an explanation, or neither", file, file)
		}
		content, err := os.ReadFile(filepath.Join(englishDir, file))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(content), "\n"+want+"\n") {
			t.Errorf("ubiquitous/%s changed after its English was written: bring internal/glossary/en/%s up to date, then set `%s`", file, file, want)
		}
	}
	for file := range english {
		if _, ok := japanese[file]; !ok {
			t.Errorf("internal/glossary/en/%s translates a term ubiquitous/ no longer has", file)
		}
	}
}
