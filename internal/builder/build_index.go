package builder

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/boykush/livt/internal/uri"
)

// buildTasks renders tasks.html: what the livt repository leaves unfinished —
// open questions, provisional rules, and un-automated rules. filterOpportunities
// are the opportunity axes every list can be filtered by, and automationKnown
// whether anything has spoken about automation at all — with nothing said, the
// un-automated list is left off rather than printed as complete.
func (b *Builder) buildTasks(open taskSet, filterOpportunities []string, automationKnown bool) error {
	sb, err := b.sidebar("task", "")
	if err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(b.OutDir, "tasks.html"))
	if err != nil {
		return err
	}
	defer f.Close()
	return renderTasks(f, b.Lang, tasksView{
		Sidebar:             sb,
		Questions:           open.Questions,
		ProposedRules:       open.ProposedRules,
		UnautomatedRules:    open.UnautomatedRules,
		FilterOpportunities: filterOpportunities,
		AutomationKnown:     automationKnown,
	})
}

// buildOpportunitiesIndex renders opportunities.html: the Opportunities hub,
// where each opportunity shows its statement and links to the boards made for
// it.
func (b *Builder) buildOpportunitiesIndex(tiles []opportunityTile) error {
	sb, err := b.sidebar("opportunity", "")
	if err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(b.OutDir, "opportunities.html"))
	if err != nil {
		return err
	}
	defer f.Close()
	return renderOpportunitiesIndex(f, b.Lang, opportunitiesIndexView{DiffGone: b.diffGoneFromList(uri.KindOpportunity), Sidebar: sb, Opportunities: tiles})
}

// buildStoriesIndex renders stories.html: the Stories list. filterOpportunities
// are the opportunity axes the list can be filtered by.
func (b *Builder) buildStoriesIndex(items []storyItem, filterOpportunities []string) error {
	sb, err := b.sidebar("story", "")
	if err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(b.OutDir, "stories.html"))
	if err != nil {
		return err
	}
	defer f.Close()
	return renderStoriesIndex(f, b.Lang, storiesIndexView{DiffGone: b.diffGoneFromList(uri.KindStory), Sidebar: sb, Stories: items, FilterOpportunities: filterOpportunities})
}

// writePage writes one page under the output root and names it, as every page
// written is.
func (b *Builder) writePage(page string, render func(*os.File) error) error {
	f, err := os.Create(filepath.Join(b.OutDir, page))
	if err != nil {
		return err
	}
	defer f.Close()
	if err := render(f); err != nil {
		return err
	}
	fmt.Printf("  %s\n", page)
	return nil
}
