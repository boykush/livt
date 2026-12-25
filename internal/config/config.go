// Package config reads livt.yaml, the site config at the root of the livt
// repository. It is optional and every field falls back to a default, so a
// repository without the file builds exactly as it did before there was one.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/boykush/livt/internal/i18n"
	"gopkg.in/yaml.v3"
)

// Path is where livt looks for the site config, relative to the directory the
// command runs in — the same place the input directories are resolved from.
const Path = "livt.yaml"

// Config is the site config as the builder consumes it: values already
// defaulted and validated, so nothing downstream has to re-check them.
type Config struct {
	// Lang is the language of the site chrome — nav labels, headings, legends,
	// empty states. It does not touch the livt repository's own prose, which is
	// rendered as written.
	Lang i18n.Lang
	// DefinitionLength is how long a term's definition may be before
	// `livt lint` warns about it, in full-width characters.
	DefinitionLength int
}

// DefaultDefinitionLength is the limit of a repository that sets none.
const DefaultDefinitionLength = 250

// Default is the config of a repository that ships no livt.yaml.
func Default() Config {
	return Config{Lang: i18n.Default, DefinitionLength: DefaultDefinitionLength}
}

// configYAML mirrors livt.yaml.
type configYAML struct {
	Lang string   `yaml:"lang"`
	Lint lintYAML `yaml:"lint"`
}

// lintYAML mirrors the lint section. The limit is a pointer so that a zero
// written down is told apart from no limit written at all.
type lintYAML struct {
	DefinitionLength *int `yaml:"definition_length"`
}

// knownFields and knownLintFields are what livt.yaml and its lint section
// define, in the order an error offers them.
// Field names are checked against this rather than by yaml's KnownFields so the
// message names the file's own vocabulary instead of livt's Go types.
var (
	knownFields     = []string{"lang", "lint"}
	knownLintFields = []string{"definition_length"}
)

// Load reads the config at path. A missing file is not an error — it is the
// common case — but a malformed or unknown value is, since it means the site
// would be built as something other than what was asked for.
func Load(path string) (Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}

	var raw configYAML
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return cfg, fmt.Errorf("%s: %w", path, err)
	}
	if err := checkFields(path, data); err != nil {
		return cfg, err
	}

	if raw.Lang != "" {
		lang := i18n.Lang(raw.Lang)
		if !lang.Valid() {
			return cfg, fmt.Errorf("%s: unknown lang %q (supported: %s)", path, raw.Lang, i18n.List())
		}
		cfg.Lang = lang
	}
	if n := raw.Lint.DefinitionLength; n != nil {
		if *n < 1 {
			return cfg, fmt.Errorf("%s: lint.definition_length is %d, want 1 or more", path, *n)
		}
		cfg.DefinitionLength = *n
	}
	return cfg, nil
}

// checkFields rejects a field livt.yaml does not define. A typo like
// `language:` would otherwise leave the default in place while looking
// configured, and a config that is quietly ignored is worse than one that
// fails. The document is walked as nodes rather than a map so the field
// reported is the first one in the file, and so it can carry its line.
func checkFields(path string, data []byte) error {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	// An empty file, or a top level that is not a mapping — the struct decode
	// above has already had its say on the latter.
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil
	}
	fields := doc.Content[0]
	if err := checkMapping(path, "livt.yaml", fields, knownFields); err != nil {
		return err
	}
	for i := 0; i+1 < len(fields.Content); i += 2 {
		if fields.Content[i].Value == "lint" {
			return checkMapping(path, "lint", fields.Content[i+1], knownLintFields)
		}
	}
	return nil
}

// checkMapping rejects the first key of a mapping that is not among known.
func checkMapping(path, owner string, mapping *yaml.Node, known []string) error {
	if mapping.Kind != yaml.MappingNode {
		return nil
	}
	// A mapping node holds its keys and values as alternating children.
	for i := 0; i < len(mapping.Content); i += 2 {
		key := mapping.Content[i]
		if !slices.Contains(known, key.Value) {
			return fmt.Errorf("%s:%d: unknown field %q (%s defines: %s)",
				path, key.Line, key.Value, owner, strings.Join(known, ", "))
		}
	}
	return nil
}
