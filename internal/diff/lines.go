package diff

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/boykush/livt/internal/uri"
)

// mappingLines is the line each item of a mapping file is written on: the line
// of its own words — a name, or a question's text — since that is the line a
// review comment on it is about. The mapping itself answers to its name, or to
// the top of the file when it has none. A file that will not read gives no
// lines, and the items it would have placed simply have nowhere to point.
func mappingLines(path, mappingURI string) map[string]int {
	lines := map[string]int{mappingURI: 1}
	data, err := os.ReadFile(path)
	if err != nil {
		return lines
	}
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) == 0 {
		return lines
	}
	root := doc.Content[0]
	if n := valueOf(root, "name"); n != nil {
		lines[mappingURI] = n.Line
	}
	parsed, _ := uri.Parse(mappingURI)
	key := parsed.StoryKey
	for _, r := range items(valueOf(root, "rules")) {
		ruleID := scalar(valueOf(r, "id"))
		lines[uri.Rule(key, ruleID)] = lineOf(r, "name")
		for _, ex := range items(valueOf(r, "examples")) {
			lines[uri.Example(key, ruleID, scalar(valueOf(ex, "id")))] = lineOf(ex, "name")
		}
	}
	for _, q := range items(valueOf(root, "questions")) {
		lines[uri.Question(key, scalar(valueOf(q, "id")))] = lineOf(q, "text")
	}
	return lines
}

// domainRuleLines is the line each domain rule's name is on in a report, by the
// rule's key: the first that names it, or the first that holds it when none does.
// JSON is read as the YAML it also is, for the lines.
func domainRuleLines(path string) map[string]int {
	lines := make(map[string]int)
	data, err := os.ReadFile(path)
	if err != nil {
		return lines
	}
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) == 0 {
		return lines
	}
	named := make(map[string]bool)
	for _, mark := range items(valueOf(doc.Content[0], "domain_rules")) {
		key := scalar(valueOf(mark, "key"))
		names := scalar(valueOf(mark, "name")) != ""
		if _, held := lines[key]; !held || names && !named[key] {
			lines[key] = lineOf(mark, "name")
			named[key] = names
		}
	}
	return lines
}

func valueOf(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func items(seq *yaml.Node) []*yaml.Node {
	if seq == nil || seq.Kind != yaml.SequenceNode {
		return nil
	}
	return seq.Content
}

func scalar(n *yaml.Node) string {
	if n == nil {
		return ""
	}
	return n.Value
}

// lineOf is the line of the item's own words, or of the item itself when it
// has none written.
func lineOf(item *yaml.Node, key string) int {
	if n := valueOf(item, key); n != nil {
		return n.Line
	}
	return item.Line
}

// nameLine is the line a file that is one item answers to: its name, in a
// Markdown file's frontmatter or at a YAML file's top level, or the top of the
// file when it has none. A file that will not read gives no line.
func nameLine(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	if filepath.Ext(path) == ".md" {
		return frontmatterNameLine(string(data))
	}
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) == 0 {
		return 1
	}
	if n := valueOf(doc.Content[0], "name"); n != nil {
		return n.Line
	}
	return 1
}

func frontmatterNameLine(text string) int {
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return 1
	}
	for i, l := range lines[1:] {
		if strings.TrimSpace(l) == "---" {
			break
		}
		if strings.HasPrefix(l, "name:") {
			return i + 2
		}
	}
	return 1
}

// inChangedFile moves a change to where the revisions' own diff can show it. One
// whose file reads the same in both was changed from elsewhere, as a rule is by a
// report that cites it, and has no line there: it is left with no place at all. One
// that is a file of its own opens at the first line that changed, since its name can
// be far from it.
func inChangedFile(c Change, base, head *Snapshot) Change {
	if c.InBase {
		return c
	}
	before, held := base.texts[c.Path]
	after := head.texts[c.Path]
	if !held {
		return c
	}
	if before == after {
		c.Path, c.Line = "", 0
		return c
	}
	if c.Status == StatusModified && c.Parent == "" && c.Kind != uri.KindMapping && c.Kind != uri.KindDomainRule {
		c.Line = firstChangedLine(before, after)
	}
	return c
}

// firstChangedLine is a line of after. Where lines were only taken away it is the
// one that moved up into their place, or the last when they were at the end.
func firstChangedLine(before, after string) int {
	a := strings.Split(strings.TrimSuffix(before, "\n"), "\n")
	b := strings.Split(strings.TrimSuffix(after, "\n"), "\n")
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	return min(i+1, len(b))
}
