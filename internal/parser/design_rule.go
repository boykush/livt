package parser

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/uri"
	"gopkg.in/yaml.v3"
)

// designRuleEntry is one design rule as written in an interface's file.
type designRuleEntry struct {
	Key             string   `yaml:"key"`
	Name            string   `yaml:"name"`
	Purpose         string   `yaml:"purpose"`
	Recommendations []string `yaml:"recommendations"`
}

// parseDesignRuleFile reads the design rules of one interface, in the order
// the file lists them. The file is YAML and nothing else: each rule is a key, a
// name, a purpose and, where it has them, recommendations, with no free text to grow. An entry without a
// usable key cannot be pointed at, so it is not a design rule; skipped counts
// those, by their position in the file, for lint to report.
func parseDesignRuleFile(path string) (rules []*domain.DesignRule, skipped []int, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var entries []designRuleEntry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	iface := strings.TrimSuffix(filepath.Base(path), ".yaml")
	seen := make(map[string]bool)
	for i, e := range entries {
		if !uri.ValidSegment(e.Key) || seen[e.Key] {
			skipped = append(skipped, i+1)
			continue
		}
		seen[e.Key] = true
		rules = append(rules, &domain.DesignRule{Interface: iface, Key: e.Key, Name: e.Name, Purpose: e.Purpose, Recommendations: e.Recommendations})
	}
	return rules, skipped, nil
}

// ParseDesignRule reads the design rule of one interface by key. Both segments
// are guarded, so an externally-supplied pair cannot walk out of the
// directory. A rule that is not written answers with an error that is
// fs.ErrNotExist, whether the interface's file or the key in it is missing.
func ParseDesignRule(designRulesDir, iface, key string) (*domain.DesignRule, error) {
	if !uri.ValidSegment(iface) || !uri.ValidSegment(key) {
		return nil, fmt.Errorf("invalid design rule reference %q", iface+"/"+key)
	}
	rules, _, err := parseDesignRuleFile(filepath.Join(designRulesDir, iface+".yaml"))
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		if r.Key == key {
			return r, nil
		}
	}
	return nil, fmt.Errorf("design rule %q: %w", iface+"/"+key, fs.ErrNotExist)
}

// ParseAllDesignRules reads every design rule: one file per interface,
// directly in the design rules directory, the filename being the interface —
// one path segment, the shape its URI carries. The glob sorts, so rules come
// out by interface, then in the order each file lists them.
func ParseAllDesignRules(designRulesDir string) ([]*domain.DesignRule, error) {
	// An unset directory holds no rules. Globbing it would read the working
	// directory's own YAML files as interfaces.
	if designRulesDir == "" {
		return nil, nil
	}
	files, err := filepath.Glob(filepath.Join(designRulesDir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	var all []*domain.DesignRule
	for _, f := range files {
		rules, _, err := parseDesignRuleFile(f)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", f, err)
		}
		all = append(all, rules...)
	}
	return all, nil
}

// DesignRulesWithoutKey lists the entries livt reads past, as "{file}: entry
// {n}": an entry with no key, a key that is not one path segment, or a key the
// same file already used.
func DesignRulesWithoutKey(designRulesDir string) ([]string, error) {
	if designRulesDir == "" {
		return nil, nil
	}
	files, err := filepath.Glob(filepath.Join(designRulesDir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range files {
		_, skipped, err := parseDesignRuleFile(f)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", f, err)
		}
		for _, n := range skipped {
			out = append(out, fmt.Sprintf("%s: entry %d", filepath.Base(f), n))
		}
	}
	return out, nil
}
