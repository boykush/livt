// Package uritest gives tests one small livt repository that holds an item for
// every shape a livt URI can take, and the URI of each. The tests that hold
// every shape to being readable and having a page go through it, so a shape
// added without an item here fails them rather than slipping past.
package uritest

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// values are what each placeholder of a template stands for in the repository
// Write makes.
var values = map[string]string{
	"story_key":       "demo",
	"rule_id":         "R-01",
	"example_id":      "EX-01",
	"question_id":     "Q-01",
	"opportunity_key": "demo",
	"term_key":        "story",
	"ctx":             "bdd",
	"interface":       "gui",
	"design_rule_key": "no-color-alone",
	"domain_rule_key": "story-has-one-map",
}

var placeholder = regexp.MustCompile(`\{([^}]+)\}`)

// Fill turns a template into the URI of the item Write makes for it. It fails
// the test on a placeholder it has no value for: a new shape needs an item
// here before anything can be said about it.
func Fill(t *testing.T, template string) string {
	t.Helper()
	return placeholder.ReplaceAllStringFunc(template, func(m string) string {
		name := m[1 : len(m)-1]
		v, ok := values[name]
		if !ok {
			t.Fatalf("uritest holds nothing for {%s} of %s: add an item for the new shape", name, template)
		}
		return v
	})
}

// Write makes the repository under root, in the layout a livt repository has.
func Write(t *testing.T, root string) {
	t.Helper()
	files := map[string]string{
		"opportunities/demo.md":                      "---\nname: デモ機会\n---\n\n誰かの課題を解くと、事業の便益が立つ\n",
		"discoveries/opportunity-canvases/demo.yaml": "canvas:\n  problems:\n    - 課題\n",
		"discoveries/usm/demo.yaml": "name: デモマップ\n" +
			"activities:\n" +
			"  - key: activity-1\n" +
			"    name: アクティビティ1\n" +
			"    steps:\n" +
			"      - key: step-1\n" +
			"        name: ステップ1\n" +
			"        stories:\n" +
			"          - name: デモストーリー\n" +
			"            key: demo\n",
		"stories/demo.md": "---\nname: デモストーリー\n---\n\n本文\n",
		"discoveries/example-mappings/demo.yaml": "rules:\n" +
			"  - id: R-01\n" +
			"    name: ルール1\n" +
			"    examples:\n" +
			"      - id: EX-01\n" +
			"        name: 実例1\n" +
			"questions:\n" +
			"  - id: Q-01\n" +
			"    text: 質問1\n",
		"ubiquitous/story.md":              "---\nname: ストーリー\n---\n\nどの文脈でも通じる定義\n",
		"ubiquitous/bdd/story.md":          "---\nname: ストーリー\n---\n\nBDD の文脈での定義\n",
		"design-rules/no-color-alone.yaml": "interfaces: [gui]\nname: 色だけに頼らない\npurpose: 色の見分けがつかなくても読めるようにする\n",
		"automations/acme/app.json": `{"repo": "acme/app", "rev": "abc1", "citations": [], "domain_rules": [` +
			`{"key": "story-has-one-map", "name": "ストーリーの載る地図は1枚", "terms": ["livt://ubiquitous/story"], "file": "story.go", "line": 3}]}`,
	}
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
