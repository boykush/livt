package parser

import (
	"fmt"
	"path/filepath"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/uri"
	"gopkg.in/yaml.v3"
)

type designRuleFrontmatter struct {
	Name string `yaml:"name"`
}

// ParseDesignRule reads the design rule of one interface by key. Both segments
// are guarded, so an externally-supplied pair cannot walk out of the directory.
func ParseDesignRule(designRulesDir, iface, key string) (*domain.DesignRule, error) {
	if !uri.ValidSegment(iface) || !uri.ValidSegment(key) {
		return nil, fmt.Errorf("invalid design rule reference %q", iface+"/"+key)
	}
	return parseDesignRuleFile(filepath.Join(designRulesDir, iface, key+".md"), iface)
}

func parseDesignRuleFile(path, iface string) (*domain.DesignRule, error) {
	key, frontmatter, body, err := splitFrontmatter(path)
	if err != nil {
		return nil, err
	}
	var fm designRuleFrontmatter
	if frontmatter != "" {
		if err := yaml.Unmarshal([]byte(frontmatter), &fm); err != nil {
			return nil, err
		}
	}
	return &domain.DesignRule{Interface: iface, Key: key, Name: fm.Name, Body: body}, nil
}

// ParseAllDesignRules reads every design rule: the files one directory below
// the design rules directory, that directory being the interface. A file at
// the root has no interface and is not a design rule, and one nested deeper is
// not read either — an interface is one path segment, the shape its URI
// carries. The glob sorts, so rules come out by interface, then by key.
func ParseAllDesignRules(designRulesDir string) ([]*domain.DesignRule, error) {
	// An unset directory holds no rules. Globbing it would read the working
	// directory's own subdirectories as interfaces.
	if designRulesDir == "" {
		return nil, nil
	}
	files, err := filepath.Glob(filepath.Join(designRulesDir, "*", "*.md"))
	if err != nil {
		return nil, err
	}
	var rules []*domain.DesignRule
	for _, f := range files {
		rule, err := parseDesignRuleFile(f, filepath.Base(filepath.Dir(f)))
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", f, err)
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

// DesignRulesWithoutInterface lists the Markdown files that sit directly in
// the design rules directory, by name. They are read by nothing: a design rule
// is kept at exactly one interface, and a file at the root names none.
func DesignRulesWithoutInterface(designRulesDir string) ([]string, error) {
	if designRulesDir == "" {
		return nil, nil
	}
	files, err := filepath.Glob(filepath.Join(designRulesDir, "*.md"))
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(files))
	for _, f := range files {
		names = append(names, filepath.Base(f))
	}
	return names, nil
}
