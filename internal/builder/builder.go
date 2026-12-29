package builder

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/boykush/livt/internal/collect"
	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/parser"
	"github.com/boykush/livt/internal/uri"
)

type Builder struct {
	OpportunitiesDir string
	CanvasesDir      string
	MappingsDir      string
	StoriesDir       string
	USMDir           string
	UbiquitousDir    string
	// DesignRulesDir holds the design rules, one file per rule.
	DesignRulesDir string
	// AutomationsDir holds the collected reports the implementation
	// repositories push. Absent is the ordinary state of a livt repository no
	// implementation points at, and the site then shows no automation at all.
	AutomationsDir string
	OutDir         string
	// Lang is the language of the site chrome, from livt.yaml. The zero value
	// renders in livt's default rather than failing, so a Builder built without
	// a config still produces a site.
	Lang i18n.Lang
	// Diff is the revision range to render a diff for, nil when the build was
	// given none. Root is the git repository those revisions are read from —
	// the directory the input directories are relative to.
	Diff *diff.Range
	Root string
	// PullRequest is the URL of the pull request the diff is reviewed in, empty
	// when there is none. Each change on the diff page then links to its line
	// there, which is where GitHub takes review comments.
	PullRequest string

	// diffResult is the range computed for the run in progress. `livt serve`
	// rebuilds on every edit and the working tree is usually the head, so the
	// diff is recomputed per build rather than held across them; the sidebar of
	// every page needs the count, which is why it is on the Builder at all.
	diffResult *diff.Result
	// diffByURI is the same result keyed for the lookup every resource page
	// makes: did this one change, and what became of it.
	diffByURI map[string]diff.Became
	// boards is which boards this run makes and where each frame lies on them.
	// Every page that is also a frame leads back through it, so it is derived
	// before the pages are written.
	boards *boardIndex
	// singlePages draws each canvas, map and mapping on a page of its own beside
	// its board. Only a diff build does, for the marks a board does not carry;
	// any other leaves at that page one that leads to the frame.
	singlePages bool
	// reports are the run's collected reports. `livt serve` rebuilds on every
	// edit, so they are reloaded per build rather than held across them.
	reports *collect.Reports
	// LivtVersion and SpecVersion are what this build was made from: the
	// binary's own version and the livt repository's revision. Passed in
	// rather than read here, so the builder shells out to nothing and a test
	// can say what a page should show.
	LivtVersion string
	SpecVersion string
	// automationKnown is whether anything at all has spoken about automation,
	// which only a collected report can. With nothing said, the axis is left
	// off the pages built after the mappings rather than drawn as every rule
	// un-automated, which would answer a question nobody asked. Set by
	// buildMappings, which runs before every page that reads it.
	automationKnown bool
}

// collected loads the reports once per build. Every surface that asks what a
// rule is automated by, or which domain rules the implementation holds,
// goes through here, so the boards and the counts cannot end up reading
// different answers.
func (b *Builder) collected() (*collect.Reports, error) {
	if b.reports == nil {
		loaded, err := collect.Load(b.AutomationsDir)
		if err != nil {
			return nil, err
		}
		b.reports = loaded
	}
	return b.reports, nil
}

// diffDirs is the input layout the diff reads a revision through, which is this
// Builder's own: the site and the diff must not drift into reading different
// places.
func (b *Builder) diffDirs() diff.Dirs {
	dirs := diff.Dirs{
		Opportunities: b.OpportunitiesDir,
		Canvases:      b.CanvasesDir,
		Mappings:      b.MappingsDir,
		Stories:       b.StoriesDir,
		USM:           b.USMDir,
		Ubiquitous:    b.UbiquitousDir,
		DesignRules:   b.DesignRulesDir,
	}
	// --reports can name a directory outside the livt repository, and git has
	// no revisions of one to read, so the diff leaves such reports out.
	if filepath.IsLocal(b.AutomationsDir) {
		dirs.Automations = b.AutomationsDir
	}
	return dirs
}

// root is where git is asked about revisions, defaulting to the directory the
// build already runs in.
func (b *Builder) root() string {
	if b.Root == "" {
		return "."
	}
	return b.Root
}

type sidebarCounts struct {
	opportunities int
	tasks         int
	boards        int
	stories       int
	terms         int
	designRules   int
}

// computeCounts tallies every resource type so the shared sidebar can show
// per-type counts on each hub page.
func (b *Builder) computeCounts() (sidebarCounts, error) {
	boards, err := b.deriveBoards()
	if err != nil {
		return sidebarCounts{}, err
	}
	stories, err := parser.ParseAllStories(b.StoriesDir)
	if err != nil {
		return sidebarCounts{}, err
	}
	mappings, err := parser.ParseAllExampleMappings(b.MappingsDir)
	if err != nil {
		return sidebarCounts{}, err
	}
	reports, err := b.collected()
	if err != nil {
		return sidebarCounts{}, err
	}
	for _, em := range mappings {
		reports.Automations().Attach(em)
	}
	terms, err := parser.ParseAllTerms(b.UbiquitousDir)
	if err != nil {
		return sidebarCounts{}, err
	}
	opportunities, err := parser.ParseAllOpportunities(b.OpportunitiesDir)
	if err != nil {
		return sidebarCounts{}, err
	}
	designRules, err := parser.ParseAllDesignRules(b.DesignRulesDir)
	if err != nil {
		return sidebarCounts{}, err
	}
	// The un-automated half is only listed where a report was collected, so the
	// badge has to ask the same question the page does.
	automationKnown := !reports.Empty()
	tasks := 0
	for _, em := range mappings {
		// Counted off the active view, so the badge matches what the Tasks page
		// lists rather than counting retired items it never shows.
		active := em.Active()
		tasks += len(active.Questions)
		for _, r := range active.Rules {
			// A provisional rule is listed until it is agreed, automated or not.
			if r.Proposed() || (automationKnown && r.ToAutomate() && !r.Automated()) {
				tasks++
			}
		}
	}
	return sidebarCounts{
		opportunities: len(opportunities),
		tasks:         tasks,
		boards:        len(boards.boards),
		stories:       len(stories),
		terms:         len(terms),
		designRules:   len(designRules),
	}, nil
}

// sidebar builds the shared navigation data for a hub page. prefix is the
// relative path back to the output root, active marks the current resource type.
func (b *Builder) sidebar(active, prefix string) (Sidebar, error) {
	c, err := b.computeCounts()
	if err != nil {
		return Sidebar{}, err
	}
	sb := Sidebar{
		Prefix:        prefix,
		Active:        active,
		LivtVersion:   b.LivtVersion,
		SpecVersion:   b.SpecVersion,
		Built:         stamp(now()),
		Opportunities: c.opportunities,
		Tasks:         c.tasks,
		Boards:        c.boards,
		Stories:       c.stories,
		Terms:         c.terms,
		DesignRules:   c.designRules,
	}
	return sb, nil
}

// generatedDirs are the output subdirectories holding one page per resource.
// Build owns their contents end to end, so it empties them on every run.
var generatedDirs = []string{"board", "other-board", "story", "mapping", "story-map", "opportunity", "opportunity-canvas", "opportunity-progress", "term", "domain-rule"}

// resetGeneratedDirs empties the per-resource output subdirectories, so a page
// for a renamed or deleted resource cannot outlive its source and keep being
// served by `livt serve`. Only these fixed subdirectories are removed, never
// OutDir itself: --out is user supplied and may point at a directory holding
// files livt did not write. The hub pages at the output root are a fixed set
// that every build rewrites, so they cannot go stale this way.
func (b *Builder) resetGeneratedDirs() error {
	for _, d := range generatedDirs {
		dir := filepath.Join(b.OutDir, d)
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func (b *Builder) Build() error {
	if err := b.resetGeneratedDirs(); err != nil {
		return err
	}
	b.reports = nil

	// Computed before any page is written, because every hub page's sidebar
	// carries the count — and because a revision that does not resolve should
	// stop the build rather than leave a site half rewritten.
	if err := b.computeDiff(); err != nil {
		return err
	}
	if err := b.checkSuccessors(); err != nil {
		return err
	}

	opportunities, err := b.opportunityIndex()
	if err != nil {
		return err
	}
	order := domain.NewOpportunityOrder(slices.Collect(maps.Values(opportunities)))

	if b.boards, err = b.deriveBoards(); err != nil {
		return err
	}

	canvasViews, err := b.buildOpportunityCanvases(opportunities)
	if err != nil {
		return err
	}

	stories, err := parser.ParseAllStories(b.StoriesDir)
	if err != nil {
		return err
	}

	maps, err := b.buildStoryMaps(opportunities, stories)
	if err != nil {
		return err
	}
	storyToMaps := maps.StoryOpportunities

	mappingViews, open, tallies, err := b.buildMappings()
	if err != nil {
		return err
	}

	var storyItems []storyItem
	var storyOpportunitySets [][]opportunityRef
	for _, story := range stories {
		mappingPath := ""
		if b.hasExampleMapping(story.Key) {
			mappingPath = "../" + b.onBoard(mappingPoint(story.Key.Value))
		}

		// Story-page links resolve from the story/ directory ("../board/..").
		opportunities := storyToMaps[story.Key.Value]

		storyOutPath := filepath.Join(b.OutDir, "story", story.Key.Value+".html")
		if err := b.buildStory(storyOutPath, story, mappingPath, opportunities, maps.StoryCards[story.Key.Value], asList(mappingViews, story.Key.Value)); err != nil {
			return err
		}
		fmt.Printf("  %s\n", strings.TrimPrefix(storyOutPath, b.OutDir+"/"))

		// List links resolve from the output root, not the story/ directory.
		listMappingPath := ""
		if mappingPath != "" {
			listMappingPath = b.onBoard(mappingPoint(story.Key.Value))
		}
		listOpportunities := rootRelativeOpportunities(opportunities)
		storyOpportunitySets = append(storyOpportunitySets, listOpportunities)
		storyItems = append(storyItems, storyItem{
			Key:           story.Key.Value,
			Name:          story.DisplayName(),
			Opportunities: listOpportunities,
			MappingPath:   listMappingPath,
			Links:         urlMetaFieldViews(story.Meta),
		})
	}

	// An opportunity's progress is summed from the mappings its stories have,
	// so its pages are built here rather than beside the maps that named those
	// stories.
	opportunityTiles, err := b.buildOpportunities(maps.MapByOpportunity, maps.StoriesByOpportunity, tallies)
	if err != nil {
		return err
	}
	if err := b.buildBoards(framed{canvases: canvasViews, maps: maps.Views, mappings: mappingViews}); err != nil {
		return err
	}

	// Unfinished items inherit their story's opportunities (mapping → story →
	// map), so the Tasks page filters on that one axis across all of its lists.
	var openOpportunitySets [][]opportunityRef
	for _, items := range [][]taskItem{open.Questions, open.ProposedRules, open.UnautomatedRules} {
		for i := range items {
			items[i].Opportunities = rootRelativeOpportunities(storyToMaps[items[i].StoryKey])
			openOpportunitySets = append(openOpportunitySets, items[i].Opportunities)
		}
	}

	if err := b.buildGlossary(); err != nil {
		return err
	}
	if err := b.buildTerms(); err != nil {
		return err
	}
	if err := b.buildDomainRules(); err != nil {
		return err
	}
	if err := b.buildDesignRules(); err != nil {
		return err
	}

	// Hub pages share the sidebar; index.html is the list of boards and the
	// site's landing page.
	if err := b.buildSearch(); err != nil {
		return err
	}
	if err := b.buildBoardsIndex(); err != nil {
		return err
	}

	if err := b.buildTasks(open, distinctOpportunityNames(openOpportunitySets, order), b.automationKnown); err != nil {
		return err
	}

	if err := b.buildInfo(); err != nil {
		return err
	}
	fmt.Printf("  tasks.html\n")

	if err := b.buildOpportunitiesIndex(opportunityTiles); err != nil {
		return err
	}
	fmt.Printf("  opportunities.html\n")

	if err := b.buildStoriesIndex(storyItems, distinctOpportunityNames(storyOpportunitySets, order)); err != nil {
		return err
	}
	fmt.Printf("  stories.html\n")

	if b.diffResult == nil {
		return b.removeDiff()
	}
	if err := b.buildDiff(); err != nil {
		return err
	}
	fmt.Printf("  %s\n", diffPage)

	return nil
}

// computeDiff reads the two revisions for this run, leaving diffResult nil when
// the build was given no range — which is what keeps the diff off a site nobody
// asked one for.
func (b *Builder) computeDiff() error {
	b.diffResult, b.diffByURI = nil, nil
	b.singlePages = b.singlePages || b.Diff != nil
	if b.Diff == nil {
		return nil
	}
	result, err := b.Diff.Compute(b.root(), b.diffDirs())
	if err != nil {
		return err
	}
	for i, c := range result.Changes {
		if c.Kind != uri.KindDomainRule || c.Page == "" {
			continue
		}
		// Only this package knows whether its term has a page to show it on.
		p, _ := uri.Parse(c.URI)
		result.Changes[i].Page = ""
		if _, onPage := b.linkName(p); onPage {
			result.Changes[i].Page = b.place(p)
		}
	}
	b.diffResult = result
	b.diffByURI = make(map[string]diff.Became, len(result.Changes))
	for _, c := range result.Changes {
		b.diffByURI[c.URI] = c.Became
	}
	return nil
}

// InputDirs is every directory Build reads, in the order the site is composed
// from them. `livt serve` watches this rather than a list of its own, so an
// input the build gained cannot end up unwatched — an edit that changes a page
// and does not reload it is indistinguishable from livt ignoring the edit.
func (b *Builder) InputDirs() []string {
	return []string{
		b.OpportunitiesDir,
		b.CanvasesDir,
		b.MappingsDir,
		b.StoriesDir,
		b.USMDir,
		b.UbiquitousDir,
		b.DesignRulesDir,
		b.AutomationsDir,
	}
}
