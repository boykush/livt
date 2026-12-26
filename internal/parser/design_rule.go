package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/uri"
	"gopkg.in/yaml.v3"
)

// designRuleFile is a design rule as written in its file.
type designRuleFile struct {
	Interfaces []string `yaml:"interfaces"`
	Name       string   `yaml:"name"`
	Purpose    string   `yaml:"purpose"`
	Behaviors  []string `yaml:"behaviors"`
}

// parseDesignRuleFile reads the one design rule a file holds. The file is YAML
// and nothing else, with no free text to grow, and its name is the rule's key.
func parseDesignRuleFile(path string) (*domain.DesignRule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f designRuleFile
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &domain.DesignRule{
		Key:        strings.TrimSuffix(filepath.Base(path), ".yaml"),
		Interfaces: f.Interfaces,
		Name:       f.Name,
		Purpose:    f.Purpose,
		Behaviors:  f.Behaviors,
	}, nil
}

// ParseDesignRule reads a design rule by key. The key is guarded, so an
// externally-supplied one cannot walk out of the directory. A rule that is not
// written answers with an error that is fs.ErrNotExist.
func ParseDesignRule(designRulesDir, key string) (*domain.DesignRule, error) {
	if !uri.ValidSegment(key) {
		return nil, fmt.Errorf("invalid design rule key %q", key)
	}
	return parseDesignRuleFile(filepath.Join(designRulesDir, key+".yaml"))
}

// ParseAllDesignRules reads every design rule: one file per rule, directly in
// the design rules directory. The glob sorts, so rules come out in key order.
func ParseAllDesignRules(designRulesDir string) ([]*domain.DesignRule, error) {
	// An unset directory holds no rules. Globbing it would read the working
	// directory's own YAML files as design rules.
	if designRulesDir == "" {
		return nil, nil
	}
	files, err := filepath.Glob(filepath.Join(designRulesDir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	var all []*domain.DesignRule
	for _, f := range files {
		rule, err := parseDesignRuleFile(f)
		if err != nil {
			return nil, fmt.Errorf("parse design rule: %w", err)
		}
		all = append(all, rule)
	}
	return all, nil
}
