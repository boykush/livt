package builder

import (
	"os"
	"path/filepath"

	"github.com/boykush/livt/internal/uri"
)

// buildTasks renders tasks.html: what the livt repository leaves unfinished —
// open questions, proposed rules, and un-automated rules. filterOpportunities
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

// buildMappingsIndex renders index.html: the Example Mappings overview and the
// site's landing page, where each mapping appears as an iframe preview card.
// filterOpportunities are the opportunity axes the list can be filtered by.
func (b *Builder) buildMappingsIndex(tiles []mappingTile, filterOpportunities []string) error {
	sb, err := b.sidebar("example-mapping", "")
	if err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(b.OutDir, "index.html"))
	if err != nil {
		return err
	}
	defer f.Close()
	return renderMappingsIndex(f, b.Lang, mappingsIndexView{DiffGone: b.diffGoneFromList(uri.KindMapping), Sidebar: sb, Mappings: tiles, FilterOpportunities: filterOpportunities})
}

// buildStoryMapsIndex renders story-maps.html: the Story Maps overview, where
// each map appears as an iframe preview card.
func (b *Builder) buildStoryMapsIndex(tiles []storyMapTile) error {
	sb, err := b.sidebar("story-map", "")
	if err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(b.OutDir, "story-maps.html"))
	if err != nil {
		return err
	}
	defer f.Close()
	return renderStoryMapsIndex(f, b.Lang, storyMapsIndexView{DiffGone: b.diffGoneFromList(uri.KindStoryMap), Sidebar: sb, StoryMaps: tiles})
}

// buildOpportunitiesIndex renders opportunities.html: the Opportunities hub,
// where each opportunity shows its statement and links to the boards made for
// it. An opportunity is not a board itself, so the hub previews none.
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
