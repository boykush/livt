// Package collect reads an implementation repository and carries what it
// found to the livt repository. One walk gathers three different things: the
// citations a repository's tests make, which are automation's, the marks
// that name its domain rules, which are codification's, and the lines that
// point at a design rule. Collecting is all they share. What a line means belongs to the package that owns its
// marker, and this one only walks, reports and loads.
package collect

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/designref"
)

// Report is one implementation repository's answer, covering the whole of it.
// That coverage is what lets a reader tell "scanned and not automated" from
// "never looked" — the absent report is the second, and needs no declaration
// anywhere to say so.
type Report struct {
	Repo        string                `json:"repo"`
	Rev         string                `json:"rev,omitempty"`
	GeneratedAt time.Time             `json:"generated_at"`
	Citations   []automation.Citation `json:"citations"`
	// DomainRules is left out of a report that found none, so a report
	// written before the field existed and one written after read the same.
	DomainRules []codification.Mark `json:"domain_rules,omitempty"`
	// DesignRuleReferences is left out when there are none, for the same
	// reason.
	DesignRuleReferences []designref.Reference `json:"design_rule_references,omitempty"`
}

// Reports are every repository's report, as the livt repository keeps them.
// None at all is the ordinary state of a livt repository nobody has pointed an
// implementation at, and it means the site shows no automation rather than
// showing everything as un-automated.
type Reports struct {
	reports      []Report
	automations  *automation.Index
	codification *codification.Index
	designRefs   *designref.Index
}

// Load reads every report under dir. A missing directory is not an error: a
// livt repository is complete without one.
func Load(dir string) (*Reports, error) {
	entries, err := reportFiles(dir)
	if err != nil {
		return nil, err
	}
	rs := &Reports{}
	for _, path := range entries {
		data, err := os.ReadFile(path) // #nosec G304 -- the path comes from walking the directory the caller named
		if err != nil {
			return nil, err
		}
		var report Report
		if err := json.Unmarshal(data, &report); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		rs.reports = append(rs.reports, report)
	}
	// Citations are gathered in the order the files were read and marks in
	// the order the reports are shown, as each was before the two were told
	// apart.
	cited := make([]automation.Reported, 0, len(rs.reports))
	for _, r := range rs.reports {
		cited = append(cited, automation.Reported{Repo: r.Repo, Rev: r.Rev, Citations: r.Citations})
	}
	rs.automations = automation.NewIndex(cited)
	sort.Slice(rs.reports, func(i, j int) bool { return rs.reports[i].Repo < rs.reports[j].Repo })
	marked := make([]codification.Reported, 0, len(rs.reports))
	for _, r := range rs.reports {
		marked = append(marked, codification.Reported{Repo: r.Repo, Rev: r.Rev, Marks: r.DomainRules})
	}
	rs.codification = codification.NewIndex(marked)
	pointed := make([]designref.Reported, 0, len(rs.reports))
	for _, r := range rs.reports {
		pointed = append(pointed, designref.Reported{Repo: r.Repo, Rev: r.Rev, References: r.DesignRuleReferences})
	}
	rs.designRefs = designref.NewIndex(pointed)
	return rs, nil
}

func reportFiles(dir string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return filepath.SkipAll
			}
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".json") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	return paths, nil
}

// Empty reports whether anything was collected at all, which is what tells
// "nobody has looked" apart from "looked and found nothing".
func (r *Reports) Empty() bool { return r == nil || len(r.reports) == 0 }

// All are the reports themselves, so a page can say whose answer it is showing
// and how old it is rather than presenting it as timeless.
func (r *Reports) All() []Report {
	if r == nil {
		return nil
	}
	return r.reports
}

// Automations answers what automates a point of the livt repository.
func (r *Reports) Automations() *automation.Index {
	if r == nil {
		return nil
	}
	return r.automations
}

// Codification holds the domain rules the repositories reported.
func (r *Reports) Codification() *codification.Index {
	if r == nil {
		return nil
	}
	return r.codification
}

// DesignRuleReferences holds the places the repositories reported as pointing
// at a design rule.
func (r *Reports) DesignRuleReferences() *designref.Index {
	if r == nil {
		return nil
	}
	return r.designRefs
}
