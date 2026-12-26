package parser

import (
	"path/filepath"
	"slices"
	"time"

	"github.com/boykush/livt/internal/domain"
)

func ParseOpportunity(path string) (*domain.Opportunity, error) {
	key, frontmatter, body, err := splitFrontmatter(path)
	if err != nil {
		return nil, err
	}

	name, meta, err := parseNamedFrontmatter(frontmatter)
	if err != nil {
		return nil, err
	}

	return &domain.Opportunity{
		Key:   domain.OpportunityKey{Value: key},
		Name:  name,
		Body:  body,
		Added: addedOn(meta),
		Meta:  meta,
	}, nil
}

// addedOn reads the day an opportunity was added, `added: 2026-08-23`. The
// field stays in the meta too, so a page shows the date its place in a list
// comes from. A value that is not a date counts as none: it costs the
// opportunity its place in the order, not the site its build.
func addedOn(meta []domain.MetaField) time.Time {
	for _, m := range meta {
		if m.Key == "added" {
			if day, err := time.Parse(time.DateOnly, m.Value); err == nil {
				return day
			}
		}
	}
	return time.Time{}
}

// ParseAllOpportunities reads every opportunity, in the order they are listed
// in: newest first.
func ParseAllOpportunities(opportunitiesDir string) ([]*domain.Opportunity, error) {
	files, err := filepath.Glob(filepath.Join(opportunitiesDir, "*.md"))
	if err != nil {
		return nil, err
	}

	var opportunities []*domain.Opportunity
	for _, f := range files {
		opportunity, err := ParseOpportunity(f)
		if err != nil {
			return nil, err
		}
		opportunities = append(opportunities, opportunity)
	}

	order := domain.NewOpportunityOrder(opportunities)
	slices.SortFunc(opportunities, func(a, b *domain.Opportunity) int {
		return order.Compare(a.Key, b.Key)
	})

	return opportunities, nil
}
