package builder

import (
	"embed"
	"encoding/json"
	"html/template"
	"io"
	"slices"
	"strings"

	"github.com/boykush/livt/internal/designref"
	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/uri"
)

//go:embed templates/*.html
var templateFS embed.FS

// funcs are the template helpers bound to one language. Only "t" varies with
// it; the rest are pure and shared by every set.
func funcs(lang i18n.Lang) template.FuncMap {
	return template.FuncMap{
		"t":                 i18n.Of(lang).T,
		"issueLabel":        issueLabel,
		"filter":            newFilterView,
		"opportunityValues": opportunityValuesJSON,
		"contextValues":     contextValuesJSON,
		"interfaceValues":   filterValuesJSON,
		"ruleAnchor":        uri.RuleAnchor,
		"exampleAnchor":     uri.ExampleAnchor,
		"questionAnchor":    uri.QuestionAnchor,
		"storyCardAnchor":   uri.StoryCardAnchor,
		"ruleBadge":         ruleBadge,
		"exampleBadge":      exampleBadge,
		"questionBadge":     questionBadge,
		"storyBadge":        storyBadge,
		"percent":           percent,
		"meter":             newMeterView,
		"tasksAnchors":      tasksAnchors,
		"designRulePage":    uri.DesignRulePage,
		"mappingPage":       uri.MappingPage,
		"storyPage":         uri.StoryPage,
		"storyMapPage":      uri.StoryMapPage,
		"opportunityPage":   uri.OpportunityPage,
		"termPage":          uri.TermPage,
		"copyURL":           newCopyURL,
		"resourceLink":      newResourceLink,
		"headSticky":        newHeadSticky,
		"premiseSticky":     newPremiseSticky,
		"stickyLink":        newStickyLink,
		"pageLink":          newPageLink,
		"storyCardSticky":   newStoryCardSticky,
		"backLink":          newBackLink,
		"boardTitle":        newBoardTitle,
		"pageSubject":       newPageSubject,
		"searchKinds":       searchKinds,
		"searchWindow":      newSearchWindow,

		"opportunityCanvasPage": uri.OpportunityCanvasPage,
		"ruleURI":               uri.Rule,
		"exampleURI":            uri.Example,
		"questionURI":           uri.Question,
	}
}

// All templates are parsed into a single set so pages can share the
// {{define "sidebar"}} partial in _sidebar.html.
var baseTmpl = template.Must(template.New("").Funcs(funcs(i18n.Default)).ParseFS(templateFS, "templates/*.html"))

// localized holds one set per language. html/template locks a set the first
// time it renders, so every language's "t" has to be bound into its own clone
// up front — baseTmpl is only ever cloned from, never executed.
var localized = localize()

func localize() map[i18n.Lang]*template.Template {
	sets := make(map[i18n.Lang]*template.Template, len(i18n.Langs))
	for _, lang := range i18n.Langs {
		sets[lang] = template.Must(baseTmpl.Clone()).Funcs(funcs(lang))
	}
	return sets
}

// templates picks the set for a language, falling back to the default for the
// zero value so a Builder left unconfigured still renders.
func templates(lang i18n.Lang) *template.Template {
	if set, ok := localized[lang]; ok {
		return set
	}
	return localized[i18n.Default]
}

// percent is a progress bar's width. A zero total reads as 0 rather than
// dividing: an opportunity that has taken on no story has not finished one.
func percent(part, total int) int {
	if total <= 0 {
		return 0
	}
	return part * 100 / total
}

// meterView is one figure on the opportunity dashboard: a count drawn as its
// share of the whole it belongs to, and the page that count can be acted on.
// Every figure gets its own meter rather than becoming a segment of another's,
// because what closes each of them differs — a test, an agreement, a
// conversation — and a segment inside someone else's bar is not a thing you can
// go and do.
type meterView struct {
	Label string
	Part  int
	Total int
	Fill  string
	// Down marks a burn-down: a count that is done when it reaches zero, as
	// against one done when it reaches Total. The fraction reads the same
	// either way, so the meter says which with a glyph beside it.
	Down bool
	// LinkLabel names the page the count is acted on; empty draws no footer.
	LinkLabel string
	LinkPath  string
}

func newMeterView(label string, part, total int, fill string, down bool, linkLabel, linkPath string) meterView {
	return meterView{Label: label, Part: part, Total: total, Fill: fill, Down: down, LinkLabel: linkLabel, LinkPath: linkPath}
}

// copyURL is what the copy-url partial draws: the key or ID of a livt resource,
// which copies the URL Href resolves to. Href names the resource's page even on
// that page, so what is copied carries no filter the reader has set.
type copyURL struct {
	Href  string
	Label string
	Class string
	// Page is the control of a whole page, in the bar at its top.
	Page bool
	// Sticky is the control of a sticky, placed in its corner.
	Sticky bool
}

func newCopyURL(href, label, class string) copyURL {
	return copyURL{Href: href, Label: label, Class: class}
}

func newCopyPageURL(href, label string) copyURL {
	return copyURL{Href: href, Label: label, Class: "text-xs text-gray-500 max-sm:p-2 -ml-1.5", Page: true}
}

// idBadge is a sticky's own ID rendered bottom-right by the id-badge partial.
// Label is the ID as the livt repository numbers it, which for an example is local to
// its rule and so shorter than Anchor. Tint follows the sticky's own
// border-{colour}-400 so the badge recedes into the card it belongs to.
type idBadge struct {
	// Page is the resource's own page, empty when the sticky is on it: a board
	// shows the sticky again as part of a frame, and there it copies the same URL.
	Page   string
	Anchor string
	Label  string
	Tint   string
}

// CopyURL places the badge in the sticky's corner. The width allowed for is the
// sticky's less a margin, plus the padding the control adds around its text.
func (b idBadge) CopyURL() copyURL {
	return copyURL{
		Href: b.Page + "#" + b.Anchor, Label: b.Label, Sticky: true,
		Class: "absolute bottom-1 right-2 max-w-[calc(100%-0.25rem)] text-[10px] " + b.Tint,
	}
}

func ruleBadge(page, ruleID string, provisional bool) idBadge {
	tint := "text-blue-400/70 hover:text-blue-600"
	if provisional {
		tint = "text-red-400/70 hover:text-red-600"
	}
	return idBadge{Page: page, Anchor: uri.RuleAnchor(ruleID), Label: ruleID, Tint: tint}
}

func exampleBadge(page, ruleID, exampleID string) idBadge {
	return idBadge{Page: page, Anchor: uri.ExampleAnchor(ruleID, exampleID), Label: exampleID, Tint: "text-green-400/70 hover:text-green-600"}
}

func questionBadge(page, questionID string) idBadge {
	return idBadge{Page: page, Anchor: uri.QuestionAnchor(questionID), Label: questionID, Tint: "text-red-400/70 hover:text-red-600"}
}

// storyBadge labels a story card with its story key. Yellow breaks the
// border-matching shade the other three share: yellow-400 on the card's
// yellow-100 is barely there, so the badge drops to yellow-600.
func storyBadge(page, storyKey string) idBadge {
	return idBadge{Page: page, Anchor: uri.StoryCardAnchor(storyKey), Label: storyKey, Tint: "text-yellow-600/70 hover:text-yellow-700"}
}

// issueLabel shortens an automation Issue URL to a sticky-sized link label:
// https://github.com/{owner}/{repo}/issues/{n} becomes "{repo}#{n}". Anything
// else falls back to its host so foreign trackers still read as a chip.
func issueLabel(url string) string {
	rest, ok := strings.CutPrefix(url, "https://")
	if !ok {
		rest, ok = strings.CutPrefix(url, "http://")
	}
	if !ok {
		return url
	}
	parts := strings.Split(rest, "/")
	if len(parts) >= 5 && parts[0] == "github.com" && parts[3] == "issues" {
		return parts[2] + "#" + parts[4]
	}
	return parts[0]
}

// opportunityRef links a card to one opportunity it belongs to. Path leads to
// the opportunity's page, or — when no opportunity file claims the map's key —
// to the story map standing in as its own opportunity. Both are relative to the
// page doing the rendering.
type opportunityRef struct {
	Key  domain.OpportunityKey
	Name string
	Path string
}

// filterView drives the shared filter bar. Param is both the query parameter the
// selection is mirrored in and the name of the axis, Label heads the chip row,
// and Values are the axes a card can be narrowed to. One bar per page, so the
// script finds its param on the bar rather than being told it twice.
type filterView struct {
	Param  string
	Label  string
	Values []string
	// Folded are the values past filterLimit, behind the button that opens them.
	Folded []string
	// Chip is the class set the bar's chips wear and Pressed the colour a
	// selected one fills with. Both follow the resource the axis narrows on, so a
	// chip in the bar reads as the same thing as the chip on a card below it.
	Chip    string
	Pressed string
}

// filterTints maps a filter axis to its resource's colour. An axis with no
// entry falls back to the neutral one rather than borrowing another resource's.
var filterTints = map[string][2]string{
	"opportunity": {"text-orange-700 bg-orange-50 border border-orange-200 hover:bg-orange-100", "#ea580c"},
	"context":     {"text-pink-700 bg-pink-50 border border-pink-200 hover:bg-pink-100", "#db2777"},
	"interface":   {"text-teal-700 bg-teal-50 border border-teal-200 hover:bg-teal-100", "#0f766e"},
}

var neutralTint = [2]string{"text-gray-700 bg-gray-50 border border-gray-200 hover:bg-gray-100", "#4b5563"}

// opportunityFilterParam is the query parameter the opportunity filter bar
// mirrors its selection in, and the name the templates pass to `filter`. An
// opportunity's page links into those lists pre-narrowed through it, so the two
// have to agree: a link written against a different name lands on the unfiltered
// list and silently shows every opportunity's items as this one's.
const opportunityFilterParam = "opportunity"

// The Tasks page keeps one list per way an item gets closed, and pages that
// count those items link straight at the list they counted — landing on the
// first of three leaves the reader to find the other two. Named here so the
// anchors the template writes and the links other pages aim cannot drift.
const (
	tasksQuestionsAnchor = "open-questions"
	tasksProposedAnchor  = "proposed-rules"
	tasksRulesAnchor     = "unautomated-rules"
)

// tasksAnchors is what the Tasks template writes onto its three sections.
func tasksAnchors() map[string]string {
	return map[string]string{
		"questions": tasksQuestionsAnchor,
		"proposed":  tasksProposedAnchor,
		"rules":     tasksRulesAnchor,
	}
}

// filterLimit is how many values a filter shows before the rest are folded, so
// that the bar does not push the list it narrows down the page. It is the number
// livt://design-rule/lists-narrow-by-opportunity names. The other axes share the
// bar and so the limit, each in its own order.
const filterLimit = 10

func newFilterView(param, label string, values []string) filterView {
	tint, ok := filterTints[param]
	if !ok {
		tint = neutralTint
	}
	shown := min(len(values), filterLimit)
	return filterView{Param: param, Label: label, Values: values[:shown], Folded: values[shown:], Chip: tint[0], Pressed: tint[1]}
}

// filterValuesJSON encodes a card's values on the filter axis as a JSON array
// for its data-filter-values attribute, the hook the client-side filter matches
// against. A card on no value serializes to "[]" so it matches no axis.
func filterValuesJSON(values []string) string {
	// A nil slice marshals to null, which the filter would fail to read as the
	// empty list it means.
	if values == nil {
		values = []string{}
	}
	b, err := json.Marshal(values)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// opportunityValuesJSON is the filter hook for a card carrying opportunity refs.
// A story on no map matches no filter axis.
func opportunityValuesJSON(refs []opportunityRef) string {
	names := make([]string, len(refs))
	for i, r := range refs {
		names[i] = r.Name
	}
	return filterValuesJSON(names)
}

// contextValuesJSON is the filter hook for a glossary row. A term holds at most
// one context, and a context-free one matches no axis: it belongs to all of
// them, so narrowing to any single context would misreport it as scoped there.
func contextValuesJSON(ctx string) string {
	if ctx == "" {
		return filterValuesJSON(nil)
	}
	return filterValuesJSON([]string{ctx})
}

// rootRelativeOpportunities rebases refs whose Path is relative to the story/
// directory ("../story-map/x.html") onto the output root ("story-map/x.html"),
// where the lists render.
func rootRelativeOpportunities(refs []opportunityRef) []opportunityRef {
	out := make([]opportunityRef, len(refs))
	for i, r := range refs {
		out[i] = opportunityRef{Key: r.Key, Name: r.Name, Path: strings.TrimPrefix(r.Path, "../")}
	}
	return out
}

// distinctOpportunityNames collects the unique opportunity names across a list's
// cards, so a list only offers filter axes that match at least one of its
// cards. They come in the order opportunities are listed in rather than the
// order the cards reach them, which a card added to one list would change.
func distinctOpportunityNames(perCard [][]opportunityRef, order domain.OpportunityOrder) []string {
	refs := slices.Concat(perCard...)
	slices.SortStableFunc(refs, func(a, b opportunityRef) int { return order.Compare(a.Key, b.Key) })
	seen := make(map[string]bool)
	var names []string
	for _, r := range refs {
		if !seen[r.Name] {
			seen[r.Name] = true
			names = append(names, r.Name)
		}
	}
	return names
}

// Sidebar is the shared navigation rendered on every hub page. Prefix is the
// relative path back to the output root ("" for root pages); Active marks the
// current resource type. The counts also decide which entries there are: a kind
// of resource the livt repository holds none of is left out of the nav.
type Sidebar struct {
	Prefix string
	Active string
	// Opportunities counts the committed opportunities, canvas or not: the
	// opportunity is the unit, and a canvas is one thing that may be said of it.
	Opportunities int
	// Tasks is what the Tasks page lists: open questions, provisional rules, and
	// accepted rules with no automation recorded.
	Tasks       int
	Boards      int
	Stories     int
	Terms       int
	DesignRules int
	// LivtVersion, SpecVersion and Built are what the foot of every page says
	// this build was made from, and the link there leads to the rest of it.
	// They sit below the nav rather than in it: none of the three is a decision or
	// a view of one, and the foot is where a version is looked for.
	LivtVersion string
	SpecVersion string
	Built       string
}

// HoldsResources reports whether the nav has any kind of resource to list.
func (s Sidebar) HoldsResources() bool {
	return s.Opportunities+s.Stories+s.Terms+s.DesignRules > 0
}

// buildInfoView is the build page: what made this site, and the reports it
// read. Every other page shows what was derived from them; this one says whose
// answer it was and when it was given.
type buildInfoView struct {
	Sidebar     Sidebar
	LivtVersion string
	SpecVersion string
	Built       string
	Reports     []buildReportRow
}

// buildReportRow is one implementation repository's report. Neither the
// repository nor the revision is a link: a report names no forge, so a URL
// built from either would be a guess.
type buildReportRow struct {
	Repo      string
	Rev       string
	Short     string
	Collected string
	Citations int
}

// storyMapRef links an opportunity to the story map drawn for it, the reverse
// of the join opportunityRef makes.
type storyMapRef struct {
	Name string
	Path string
}

// rootRelativeMap rebases a ref written for a page under a subdirectory onto
// the output root, where the hub lists render (mirrors rootRelativeOpportunities).
func rootRelativeMap(ref *storyMapRef) *storyMapRef {
	if ref == nil {
		return nil
	}
	return &storyMapRef{Name: ref.Name, Path: strings.TrimPrefix(ref.Path, "../")}
}

// opportunityTile is one card on the Opportunities hub. Statement is the
// opportunity's own body — the one thing a reader scanning the list needs —
// and CanvasPath is empty where no canvas session has been held for it yet.
type opportunityTile struct {
	Key        string
	Name       string
	Statement  template.HTML
	CanvasPath string
	StoryMap   *storyMapRef
	Links      []metaFieldView
	// Progress is the same reading the opportunity's own page leads with, so a
	// reader scanning the hub sees which opportunity is moving without opening
	// each one. Its paths are written for that page and are not followed here.
	Progress opportunityProgress
}

type opportunitiesIndexView struct {
	DiffGone      *diffGoneView
	Sidebar       Sidebar
	Opportunities []opportunityTile
}

// opportunityView is one opportunity's own page. CanvasPath is empty when no
// canvas has been filled in for it, the same way storyView.MappingPath is.
type opportunityView struct {
	Diff        *diffMarkView
	Opportunity *domain.Opportunity
	Body        template.HTML
	Meta        []metaFieldView
	CanvasPath  string
	// ProgressPath is empty when the opportunity has taken on no story, the
	// same way CanvasPath is empty when no canvas has been filled in.
	ProgressPath string
	// StoryMap is nil when no map has been drawn for the opportunity.
	StoryMap *storyMapRef
	Progress opportunityProgress
}

// opportunityProgressView is one opportunity's progress on a page of its own.
// The opportunity's page carries the two gauges and leads here for the reading
// story by story.
type opportunityProgressView struct {
	OpportunityKey  string
	OpportunityName string
	Progress        opportunityProgress
}

// opportunityCanvasView is the sheet. Panels are its three columns, since the
// canvas is laid out by zone rather than by the order its boxes are filled in.
type opportunityCanvasView struct {
	Diff            *diffMarkView
	OpportunityKey  string
	OpportunityName string
	// OpportunityPath is empty when no opportunity file shares the key, the same
	// way a mapping's StoryPath is empty when its story has no card.
	OpportunityPath string
	// StoryMap is the opportunity's story map beside this frame, with no Path
	// when there is none.
	StoryMap   storyMapRef
	Panels     domain.CanvasPanels
	Ubiquitous []termCard
}

type storyItem struct {
	Key           string
	Name          string
	Opportunities []opportunityRef
	MappingPath   string
	Links         []metaFieldView
}

// metaFieldView renders one Story frontmatter field. Href is non-empty only when
// Value is an http(s) URL, so templates branch on its presence to link the value
// (mirrors termCard.Href) instead of carrying a boolean.
type metaFieldView struct {
	Key   string
	Value string
	Href  string
}

func isHTTPURL(s string) bool {
	return strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")
}

// metaFieldViews maps every frontmatter field to a view, auto-linking URL values.
func metaFieldViews(meta []domain.MetaField) []metaFieldView {
	views := make([]metaFieldView, 0, len(meta))
	for _, m := range meta {
		view := metaFieldView{Key: m.Key, Value: m.Value}
		if isHTTPURL(m.Value) {
			view.Href = m.Value
		}
		views = append(views, view)
	}
	return views
}

// urlMetaFieldViews keeps only URL-valued fields, used as quick-link chips on the
// Stories list.
func urlMetaFieldViews(meta []domain.MetaField) []metaFieldView {
	var views []metaFieldView
	for _, m := range meta {
		if isHTTPURL(m.Value) {
			views = append(views, metaFieldView{Key: m.Key, Value: m.Value, Href: m.Value})
		}
	}
	return views
}

type storiesIndexView struct {
	DiffGone            *diffGoneView
	Sidebar             Sidebar
	Stories             []storyItem
	FilterOpportunities []string
}

// taskItem is one unfinished thing lifted off its example mapping onto the Tasks
// page. It carries no status derived from an issue: the build may not ask GitHub
// (livt://mapping/show-automation-status-per-rule/rule/R-02). Kind ("question",
// "proposed-rule" or "rule") picks the sticky colour it wears on its board;
// BoardPath leads to that sticky on the opportunity's board, Page is the sticky's own
// URL to copy, and StoryPath is empty with no page.
type taskItem struct {
	Kind     string
	ID       string
	Text     string
	StoryKey string
	// MappingName is what the board's yellow sticky reads, so the chip and the
	// sticky it stands for cannot name the same board two ways.
	MappingName string
	StoryPath   string
	BoardPath   string
	Page        string
	// DecisionMakers says who a provisional rule is waiting on, where the rule
	// names them. Empty for every other kind of item.
	DecisionMakers []string
	Opportunities  []opportunityRef
}

// tasksView is what the livt repository leaves unfinished, one list per way of
// closing it: questions by a conversation, provisional rules by agreement,
// un-automated rules by a test. One FilterOpportunities set serves every list,
// since a single filter bar drives the page.
type tasksView struct {
	Sidebar             Sidebar
	Questions           []taskItem
	ProposedRules       []taskItem
	UnautomatedRules    []taskItem
	FilterOpportunities []string
	// AutomationKnown says whether the un-automated list is on the page at all.
	// Empty because every rule is covered and empty because nothing has been
	// collected are different answers, and only the first is worth printing.
	AutomationKnown bool
}

// glossaryCard is one row of the glossary table. Anchor is the row's id — the
// term's reference, which carries its context — while Key stays the bare key the
// file is named for, so two rows sharing a key still read as the same word meant
// two ways rather than as two unrelated ones.
type glossaryCard struct {
	Anchor string
	Ctx    string
	Key    string
	Name   string
	// Path leads to the term's own page.
	Path       string
	Definition template.HTML
	// DomainRules are the rules that point at the term. The row shows their
	// names alone; where each is written stays on the term's page.
	DomainRules []domainRuleRow
	// Diff is the note the row carries when the term changed between the
	// revisions a diff build was given, nil otherwise.
	Diff *diffMarkView
}

// termView is one term's own page: what the livt repository says the word
// means, what the domain code promises about it, and where the team uses it.
// Prefix is the way back to the output root, one level deeper for a term in a
// context than for one without.
type termView struct {
	Prefix     string
	Ctx        string
	Key        string
	Name       string
	Definition template.HTML
	Diff       *diffMarkView
	Rules      []domainRuleRow
	Boards     []termBoardGroup
}

// termBoardGroup is the boards of one kind that list a term.
type termBoardGroup struct {
	// Label is the message id of the kind's name.
	Label  string
	Kind   uri.Kind
	Boards []termBoardLink
}

type termBoardLink struct {
	Name string
	Href string
}

// domainRuleRow is one domain rule as the implementation holds it. The
// row decides nothing: a rule with no name shows its key, and one named two
// ways shows both, because the implementation is where either is put right.
type domainRuleRow struct {
	Anchor string
	Key    string
	Names  []string
	Places []domainRulePlaceView
	// Standing are the rules of the example mappings that name this one. Their
	// pages are written from the root of the site, and Prefix leads there.
	Standing []standingRule
	Prefix   string
}

// standingRule is one rule of an example mapping that stands on a domain rule.
// Mapping says which board it is on, since a rule's text alone need not.
type standingRule struct {
	Name     string
	Mapping  string
	Page     string
	Proposed bool
}

// domainRulePlaceView is one line the rule was read from. Named marks the
// line that gives the rule its name.
type domainRulePlaceView struct {
	Label string
	Line  int
	URL   string
	Named bool
}

// glossaryView is the whole ubiquitous language as one table. Contexts are the
// axes it can be narrowed to, omitting the context-free terms — they have no
// axis of their own.
type glossaryView struct {
	DiffGone *diffGoneView
	Sidebar  Sidebar
	Terms    []glossaryCard
	Contexts []string
}

// diffView is what changed between two revisions, gathered by resource type.
// Base and Head are the short hashes git resolved; an empty Head is the working
// tree, which the page says in words because it has no hash to print.
type diffView struct {
	Base      string
	Head      string
	Added     int
	Changed   int
	Withdrawn int
	Sections  []diffSectionView
}

// diffSectionView is one resource type's changes. Mappings come as Groups, one
// per mapping, since the list folds them; every other type has Items alone.
type diffSectionView struct {
	Label  string
	Groups []diffGroupView
	Items  []diffItemView
}

// diffGroupView is one mapping in the list. Status is set only when the mapping
// itself was added, changed or withdrawn; Count is every changed URI under it.
type diffGroupView struct {
	Title  string
	Status string
	Count  int
	Items  []diffItemView
}

// diffItemView is one thing a reviewer picks from the list and compares: a
// rule with the examples that changed under it, or anything else on its own.
// Anchor is the head card's, which is what a link to the item lands on.
type diffItemView struct {
	Anchor   string
	Title    string
	Summary  string
	Status   string
	URI      string
	Path     string
	Examples int
	Before   []diffCardView
	After    []diffCardView
}

// diffCardView is one sticky on one side of an item. Empty stands where the
// side held nothing — before an addition — and Ghost is a withdrawal, drawn
// struck through. Anchor is set on the after side only, so an id is unique.
type diffCardView struct {
	Anchor string
	Title  string
	Status string
	URI    string
	Path   string
	Tone   string
	Nested bool
	Empty  bool
	Ghost  bool
	Lines  []diffLineView
	// Comment opens the card's line in the pull request, empty with no pull
	// request or on a side the change cannot be commented from.
	Comment string
}

// diffLineView is one line of an entry's diff, Op being git diff's own " ", "+"
// or "-" so the page needs no legend to be read. Text is the whole line; Parts
// is the same value broken into what stayed and what moved, and is set only on
// the two halves of a rewording.
type diffLineView struct {
	Op    string
	Label string
	Text  string
	Parts []diffPartView
	// Href is the value itself when it is an http(s) URL, as on a story's
	// own page, so a link in the record stays one to follow from the diff.
	Href string
	// HTML is a run of body lines rendered as markdown, with its changes
	// marked inline. When set, it stands for the whole run.
	HTML template.HTML
}

// diffPartView is a run of a reworded line, marked where it changed.
type diffPartView struct {
	Changed bool
	Text    string
}

type storyView struct {
	Story         *domain.Story
	Body          template.HTML
	Meta          []metaFieldView
	MappingPath   string
	Opportunities []opportunityRef
	// StoryCards are the story's own cards on the maps it sits on.
	StoryCards []storyMapRef
	// Mapping is the story's example mapping as a list, nil while it has none.
	Mapping *mappingView
	Diff    *diffMarkView
}

// termCard is a referenced ubiquitous language term, one line of the pink sticky
// a board lists its terms on. Href is the link to its page, or empty when the reference
// resolves to no term file (then it is shown without a link). Ctx is shown on
// the sticky when the term has one: the display name alone would not say which
// context's meaning a board is reaching for.
type termCard struct {
	Name string
	Ctx  string
	Href string
}

type mappingView struct {
	// Back leads to the mapping's frame on its board. Page is the mapping's own
	// page, set only where it is drawn as such a frame.
	Back backLink
	Page string
	// List says the mapping is drawn as the list on its story's page. A link to a
	// sticky lands on the board, so nothing in the list has an id to land on.
	List bool
	// OnMap leads to the story's card on the story map beside this frame, with no
	// Path when it has none.
	OnMap storyMapRef
	// Name is the board's, which its yellow sticky reads; StoryPath still leads
	// to the story when there is one, however differently the two are named.
	Name       string
	StoryPath  string
	Mapping    *domain.ExampleMapping
	Ubiquitous []termCard
	Diff       *diffMarkView
	// Ghosts marks the stickies the board is only showing because they were
	// withdrawn in this diff. What became of them is on their own mark; this
	// only says to draw them as no longer agreed.
	Ghosts map[string]bool
	// DiffMarks is every changed URI on this board, keyed by URI: the stickies
	// are rendered straight off the domain types, so the mark is looked up
	// beside each rather than carried on it.
	DiffMarks map[string]*diffMarkView
	// Fade steps back every sticky without a mark, on a board where one changed.
	Fade bool
	// AutomationKnown says whether the automation axis is drawn at all.
	AutomationKnown bool
	// DomainRuleHrefs leads from a domain rule a rule names to where it is
	// written up, keyed by the rule's key. A key with no entry has no page to
	// go to and is shown without a link.
	DomainRuleHrefs map[string]string
	// DomainRuleTerms names the term each of those domain rules is about.
	DomainRuleTerms map[string]string
	// Links are the design rules and domain rules the board's rules point at,
	// as stickies of their own above the rules, with the arrows down to them.
	Links boardLinks
}

func renderTasks(w io.Writer, lang i18n.Lang, view tasksView) error {
	return templates(lang).ExecuteTemplate(w, "tasks.html", view)
}

func renderBuildInfo(w io.Writer, lang i18n.Lang, view buildInfoView) error {
	return templates(lang).ExecuteTemplate(w, "build.html", view)
}

func renderBoardsIndex(w io.Writer, lang i18n.Lang, view boardsIndexView) error {
	return templates(lang).ExecuteTemplate(w, "boards.html", view)
}

func renderHome(w io.Writer, lang i18n.Lang, view homeView) error {
	return templates(lang).ExecuteTemplate(w, "index.html", view)
}

func renderBoard(w io.Writer, lang i18n.Lang, view boardView) error {
	return templates(lang).ExecuteTemplate(w, "board.html", view)
}

// movedView is a page that only leads to where its content went. On is what a
// sticky's id starts with there.
type movedView struct {
	To string
	On string
}

func renderMoved(w io.Writer, lang i18n.Lang, view movedView) error {
	return templates(lang).ExecuteTemplate(w, "moved.html", view)
}

func renderOpportunitiesIndex(w io.Writer, lang i18n.Lang, view opportunitiesIndexView) error {
	return templates(lang).ExecuteTemplate(w, "opportunities.html", view)
}

func renderOpportunity(w io.Writer, lang i18n.Lang, view opportunityView) error {
	return templates(lang).ExecuteTemplate(w, "opportunity.html", view)
}

func renderOpportunityProgress(w io.Writer, lang i18n.Lang, view opportunityProgressView) error {
	return templates(lang).ExecuteTemplate(w, "opportunity_progress.html", view)
}

func renderOpportunityCanvas(w io.Writer, lang i18n.Lang, view opportunityCanvasView) error {
	return templates(lang).ExecuteTemplate(w, "opportunity_canvas.html", view)
}

func renderStoriesIndex(w io.Writer, lang i18n.Lang, view storiesIndexView) error {
	return templates(lang).ExecuteTemplate(w, "stories.html", view)
}

func renderStory(w io.Writer, lang i18n.Lang, story *domain.Story, body template.HTML, mappingPath string, opportunities []opportunityRef, storyCards []storyMapRef, mapping *mappingView, mark *diffMarkView) error {
	return templates(lang).ExecuteTemplate(w, "story.html", storyView{
		Story:         story,
		Body:          body,
		Meta:          metaFieldViews(story.Meta),
		MappingPath:   mappingPath,
		Opportunities: opportunities,
		StoryCards:    storyCards,
		Mapping:       mapping,
		Diff:          mark,
	})
}

// renderMapping draws the board from the mapping's active view: a retired
// sticky is off the wall, whichever kind it is, so the board shows what the
// team has agreed today.
func renderMapping(w io.Writer, lang i18n.Lang, bd board, name, storyPath string, ubiquitous []termCard, diff *diffMarkView, marks map[string]*diffMarkView) error {
	return templates(lang).ExecuteTemplate(w, "mapping.html", newMappingView(bd, name, storyPath, ubiquitous, diff, marks))
}

// Issued says whether any rule has an issue, which the legend then explains.
func (v mappingView) Issued() bool {
	return v.Mapping != nil && slices.ContainsFunc(v.Mapping.Rules, func(r domain.Rule) bool { return len(r.Issues) > 0 })
}

// StickyID is a sticky's id where the mapping is drawn: its anchor on the mapping's
// own page, and within the mapping's frame on a board.
func (v mappingView) StickyID(anchor string) string {
	if v.List {
		return ""
	}
	if v.Page == "" {
		return anchor
	}
	return uri.FrameAnchor(uri.KindMapping, v.Mapping.StoryKey.Value) + "-" + anchor
}

func newMappingView(bd board, name, storyPath string, ubiquitous []termCard, diff *diffMarkView, marks map[string]*diffMarkView) mappingView {
	return mappingView{
		Back: bd.Back, Name: name, StoryPath: storyPath, Mapping: bd.Mapping,
		Ubiquitous: ubiquitous, Diff: diff, Ghosts: bd.Ghosts, DiffMarks: marks, Fade: bd.Fade,
		AutomationKnown: bd.AutomationKnown, DomainRuleHrefs: bd.DomainRuleHrefs,
		DomainRuleTerms: bd.DomainRuleTerms, Links: linkBoard(bd.Mapping, bd.DomainRuleHrefs, bd.DomainRuleTerms),
	}
}

func renderStoryMap(w io.Writer, lang i18n.Lang, view storyMapView) error {
	return templates(lang).ExecuteTemplate(w, "story_map.html", view)
}

func renderGlossary(w io.Writer, lang i18n.Lang, view glossaryView) error {
	return templates(lang).ExecuteTemplate(w, "glossary.html", view)
}

// designRulesView is the page every design rule is on.
type designRulesView struct {
	Sidebar    Sidebar
	Interfaces []string
	Rules      []designRuleCard
}

// designRuleCard is one design rule as the page shows it.
type designRuleCard struct {
	Key        string
	Interfaces []string
	Name       string
	URI        string
	Purpose    string
	Behaviors  []string
	// References are the places in implementation repositories that point
	// at the rule. They say nothing about the rule being kept, so the page
	// lists them and marks no rule as lacking one.
	References []designref.Place
	// Rules are the rules of example mappings that take their name from this
	// design rule: where the stories say it holds.
	Rules []namedByDesignRule
}

// namedByDesignRule is one rule of an example mapping that points at a design
// rule.
type namedByDesignRule struct {
	Mapping string
	RuleID  string
	Name    string
	Href    string
}

func renderDesignRules(w io.Writer, lang i18n.Lang, view designRulesView) error {
	return templates(lang).ExecuteTemplate(w, "design-rules.html", view)
}

func renderTerm(w io.Writer, lang i18n.Lang, view termView) error {
	return templates(lang).ExecuteTemplate(w, "term.html", view)
}

func renderDiff(w io.Writer, lang i18n.Lang, view diffView) error {
	return templates(lang).ExecuteTemplate(w, "diff.html", view)
}
