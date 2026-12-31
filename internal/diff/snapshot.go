// Package diff says what changed between two revisions of a livt repository,
// one livt URI at a time. The unit is the URI rather than the file or the line
// because that is the address a reader already has for a rule, an example, or a
// term: a reviewer reading a YAML diff has to rebuild the decisions from indentation
// and quoting before the change means anything.
package diff

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/collect"
	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/parser"
	"github.com/boykush/livt/internal/uri"
)

// Dirs are the livt repository's input directories, relative to the root they
// are read from — which is what lets the same layout name a path inside the
// repository for git to export and a path inside the export to read it back
// from. One revision is snapshotted by rebasing them onto the tree git wrote,
// so neither side knows which of the two it is looking at.
type Dirs struct {
	Opportunities string
	Canvases      string
	Mappings      string
	Stories       string
	USM           string
	Ubiquitous    string
	// Automations holds the collected reports. Empty reads none: a reports
	// directory the repository does not hold has no revisions to read.
	Automations string
	// DesignRules holds the design rules, which are resources of their own and
	// which a rule of a mapping may take its name from. Empty reads none, and
	// such a rule goes by its key.
	DesignRules string
}

func (d Dirs) under(root string) Dirs {
	rebased := Dirs{
		Opportunities: filepath.Join(root, d.Opportunities),
		Canvases:      filepath.Join(root, d.Canvases),
		Mappings:      filepath.Join(root, d.Mappings),
		Stories:       filepath.Join(root, d.Stories),
		USM:           filepath.Join(root, d.USM),
		Ubiquitous:    filepath.Join(root, d.Ubiquitous),
	}
	if d.Automations != "" {
		rebased.Automations = filepath.Join(root, d.Automations)
	}
	if d.DesignRules != "" {
		rebased.DesignRules = filepath.Join(root, d.DesignRules)
	}
	return rebased
}

// paths lists the directories as the repository holds them, for git to export.
func (d Dirs) paths() []string {
	paths := []string{d.Opportunities, d.Canvases, d.Mappings, d.Stories, d.USM, d.Ubiquitous}
	if d.Automations != "" {
		paths = append(paths, d.Automations)
	}
	if d.DesignRules != "" {
		paths = append(paths, d.DesignRules)
	}
	return paths
}

// Field is one line of an entry: a value, and what the thing holding it is
// called. Label is empty when the value is the item's own text — a rule is its
// text, not the value of a `name` key, and a diff that spelled the key would be
// a prettier YAML diff rather than a different reading of one.
type Field struct {
	Label string
	// Translate marks Label as a message catalog key. What livt names, livt
	// translates; what the livt repository named — a frontmatter key — is its
	// own word and is carried through as written.
	Translate bool
	Value     string
	// Prose marks a line of a markdown body, so a page can render the run of
	// them as the markdown it is rather than as source.
	Prose bool
	// Key is the value's own key in the record, where it has one. It is no part of
	// what the field says, so a key that was added or changed is no change.
	Key string
}

// same says whether two fields read the same.
func (f Field) same(g Field) bool {
	f.Key, g.Key = "", ""
	return f == g
}

func (f Field) keyed(key string) Field {
	f.Key = key
	return f
}

// Labels livt puts on its own fields. Where the site already has a word for
// something, that word is reused rather than a second one minted here.
const (
	LabelStatus        = "diff.field.status"
	LabelAutomated     = "mapping.automated-title"
	LabelIssue         = "diff.field.issue"
	LabelDecisionMaker = "diff.field.decision-maker"
	LabelDomainRule    = "diff.field.domain-rule"
	LabelSupersededBy  = "diff.field.superseded-by"
	LabelRetired       = "diff.field.retired"
	LabelRelease       = "diff.field.release"
	LabelInterface     = "label.interface"
	LabelPurpose       = "diff.field.purpose"
	LabelBehavior      = "diff.field.behavior"
	LabelRepository    = "build.repo"
	LabelTerms         = "nav.ubiquitous"
	LabelActivity      = "label.activity"
	LabelStep          = "label.step"
	LabelStory         = "label.story"
	// canvasLabelPrefix addresses a canvas box's heading, which the sheet
	// already reads off the same key.
	canvasLabelPrefix = "canvas."
	// statusPrefix addresses a rule status as a word rather than as the value
	// written in the file.
	statusPrefix = "diff.status."
)

// Entry is one addressable point of the livt repository at one revision: the
// URI it answers to, what to call it on a page, and its own fields. Only its
// own — a rule's text is no part of its mapping's entry, so a reworded rule is
// one change rather than two.
type Entry struct {
	URI  string
	Kind uri.Kind
	// Parent is the mapping a rule, example, or question hangs off, so the diff
	// can gather them under it. Empty on everything addressed in its own right.
	Parent string
	Title  string
	Fields []Field
	// Path and Line are where the entry is written, so a review can be taken
	// to the line on the forge. Path is relative to the repository root once
	// the snapshot is rebased; empty where livt does not track the file.
	Path string
	Line int
	// Live is whether the entry is agreed in this revision. A rule closed and an
	// example or question retired are still on file, and still have to be read
	// back by their URI, but they no longer hold.
	Live bool
}

// Snapshot is every entry of one revision, in the order the livt repository
// reads — a mapping's rules, examples, and questions by their IDs, everything
// else as its directory lists it.
type Snapshot struct {
	Entries []Entry
	byURI   map[string]int
	// texts is each entry's file as this revision holds it, by its path in the
	// repository. Only rebase fills it in.
	texts map[string]string
}

// rebase makes every entry's path relative to the root it was read under, so
// a revision read from a temporary export names the file as the repository
// does. It keeps the file's text too, since the export is gone once it is read.
func (s *Snapshot) rebase(root string) {
	s.texts = make(map[string]string)
	for i, e := range s.Entries {
		if e.Path == "" {
			continue
		}
		if rel, err := filepath.Rel(root, e.Path); err == nil {
			s.Entries[i].Path = filepath.ToSlash(rel)
			if _, held := s.texts[s.Entries[i].Path]; !held {
				if text, err := os.ReadFile(e.Path); err == nil {
					s.texts[s.Entries[i].Path] = string(text)
				}
			}
		}
	}
}

func (s *Snapshot) add(e Entry) {
	s.byURI[e.URI] = len(s.Entries)
	s.Entries = append(s.Entries, e)
}

// index is where the URI sits in reading order, and whether it is held at all.
func (s *Snapshot) index(uri string) (int, bool) {
	i, ok := s.byURI[uri]
	return i, ok
}

func (s *Snapshot) get(uri string) (Entry, bool) {
	i, ok := s.byURI[uri]
	if !ok {
		return Entry{}, false
	}
	return s.Entries[i], true
}

// Scan reads every input directory into one snapshot. A directory that does not
// exist reads as empty rather than failing: a revision from before a resource
// type existed is a legitimate side of a diff, and the whole point is to show
// what it did not have.
func Scan(dirs Dirs) (*Snapshot, error) {
	s := &Snapshot{byURI: make(map[string]int)}
	for _, scan := range []func(*Snapshot, Dirs) error{
		scanMappings,
		scanOpportunities,
		scanStoryMaps,
		scanStories,
		scanTerms,
		scanDomainRules,
		scanDesignRules,
	} {
		if err := scan(s, dirs); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func scanMappings(s *Snapshot, dirs Dirs) error {
	mappings, err := parser.ParseAllExampleMappings(dirs.Mappings)
	if err != nil {
		return err
	}
	// A rule that points at a design rule is compared by the words it shows,
	// so rewording the design rule shows on every rule that takes its name.
	parser.ResolveAllDesignRules(mappings, dirs.DesignRules)
	automations, err := loadAutomations(dirs.Automations)
	if err != nil {
		return err
	}
	for _, em := range mappings {
		key := em.StoryKey.Value
		mappingURI := uri.Mapping(key)
		path := filepath.Join(dirs.Mappings, key+".yaml")
		lines := mappingLines(path, mappingURI)
		// Named as its board is, since the mapping heads a group of rules. Its own
		// name is a line only when it has one: every nameless mapping carrying a
		// blank line would add one to each mapping a diff adds.
		fields := listed(LabelTerms, em.Ubiquitous)
		if em.Name != "" {
			fields = append([]Field{text(em.Name)}, fields...)
		}
		s.add(Entry{
			URI:    mappingURI,
			Kind:   uri.KindMapping,
			Live:   true,
			Title:  em.DisplayName(parser.FindStoryByKey(dirs.Stories, em.StoryKey)),
			Fields: fields,
			Path:   path,
			Line:   lines[mappingURI],
		})
		// Scanned as recorded rather than as the board shows it: a retirement
		// and an agreement are exactly the changes a reviewer came for, and
		// Active() is what hides them.
		for _, r := range byID(em.Rules, func(r domain.Rule) string { return r.ID }) {
			s.add(withAutomation(Entry{
				URI:    uri.Rule(key, r.ID),
				Kind:   uri.KindRule,
				Parent: mappingURI,
				Title:  r.ID,
				Fields: ruleFields(r),
				Path:   path,
				Line:   lines[uri.Rule(key, r.ID)],
				Live:   r.Status.Active(),
			}, automations))
			for _, ex := range byID(r.Examples, func(ex domain.Example) string { return ex.ID }) {
				s.add(withAutomation(Entry{
					URI:    uri.Example(key, r.ID, ex.ID),
					Kind:   uri.KindExample,
					Parent: mappingURI,
					Title:  r.ID + " " + ex.ID,
					Fields: itemFields(ex.Name, ex.Retired, ex.SupersededBy),
					Path:   path,
					Line:   lines[uri.Example(key, r.ID, ex.ID)],
					// An example under a closed rule went with it: the statement
					// it illustrates is no longer one the team agrees to.
					Live: !ex.Retired && r.Status.Active(),
				}, automations))
			}
		}
		for _, q := range byID(em.Questions, func(q domain.Question) string { return q.ID }) {
			s.add(Entry{
				URI:    uri.Question(key, q.ID),
				Kind:   uri.KindQuestion,
				Parent: mappingURI,
				Title:  q.ID,
				Fields: itemFields(q.Text, q.Retired, q.SupersededBy),
				Path:   path,
				Line:   lines[uri.Question(key, q.ID)],
				Live:   !q.Retired,
			})
		}
	}
	return nil
}

// byID orders a mapping's items the way their IDs read rather than the way the
// file lists them. The ID is the item's address and never moves; a line is
// wherever an author put it, and following it scatters a rule's withdrawals
// among the additions that replaced them — the one pair a review reads side by
// side. The file's own order is the board's to keep, and the board keeps it.
func byID[T any](items []T, id func(T) string) []T {
	ordered := slices.Clone(items)
	slices.SortStableFunc(ordered, func(a, b T) int { return compareID(id(a), id(b)) })
	return ordered
}

// compareID orders two IDs by the number they end in rather than by spelling,
// so EX-10 follows EX-9 in a livt repository that does not pad to two digits.
// An ID ending in no number has none to be ordered by, and keeps its spelling.
func compareID(a, b string) int {
	if an, bn := idNumber(a), idNumber(b); an != bn {
		return cmp.Compare(an, bn)
	}
	return strings.Compare(a, b)
}

// idNumber is the number an ID ends in — the NN of R-NN — or -1 for an ID that
// ends in no digits, which sorts it ahead of every numbered one.
func idNumber(id string) int {
	digits := len(id)
	for digits > 0 && id[digits-1] >= '0' && id[digits-1] <= '9' {
		digits--
	}
	n, err := strconv.Atoi(id[digits:])
	if err != nil {
		return -1
	}
	return n
}

// ruleFields always spells the status, so a provisional rule being agreed reads as the
// one-line change it is rather than as a line appearing out of nowhere — and so
// a rule that writes its default explicitly diffs against one that omits it as
// no change at all. The status is carried as a message key, since the site has
// words for these and "accepted" is the spelling in the file, not the reading.
//
// A domain rule is carried by its key, which is what the mapping decided. Its
// name is the implementation's, and carrying it here would show every rule that
// names it as changed whenever the implementation reworded it.
func ruleFields(r domain.Rule) []Field {
	fields := []Field{text(r.Name), StatusField(r.Status.OrDefault())}
	fields = append(fields, listed(LabelDecisionMaker, r.DecisionMakers)...)
	for _, ref := range r.DomainRules {
		fields = append(fields, labelled(LabelDomainRule, ref.Key))
	}
	fields = append(fields, listed(LabelIssue, r.Issues)...)
	return append(fields, listed(LabelSupersededBy, r.SupersededBy)...)
}

// itemFields renders an example or a question, which are the same shape: their
// own text, and what became of them.
func itemFields(body string, retired bool, supersededBy []string) []Field {
	fields := []Field{text(body)}
	if retired {
		fields = append(fields, flag(LabelRetired))
	}
	return append(fields, listed(LabelSupersededBy, supersededBy)...)
}

// loadAutomations reads the revision's reports. No directory named reads as
// nothing collected, the same as a directory the revision does not hold.
func loadAutomations(dir string) (*automation.Index, error) {
	if dir == "" {
		return nil, nil
	}
	reports, err := collect.Load(dir)
	if err != nil {
		return nil, err
	}
	return reports.Automations(), nil
}

// withAutomation lines up the implementation repositories whose tests cite the
// entry, each once. Whether a repository cites it is what a report's pull
// request is opened over; which test, on which line, moves on every scan. An
// entry that is not agreed gets none: the board counts it nowhere, and one
// retired in both revisions must stay out of the diff whatever its tests do.
func withAutomation(e Entry, idx *automation.Index) Entry {
	if !e.Live {
		return e
	}
	var repos []string
	for _, a := range idx.For(e.URI) {
		repos = append(repos, a.Repo)
	}
	slices.Sort(repos)
	e.Fields = append(e.Fields, listed(LabelAutomated, slices.Compact(repos))...)
	return e
}

func scanOpportunities(s *Snapshot, dirs Dirs) error {
	opportunities, err := parser.ParseAllOpportunities(dirs.Opportunities)
	if err != nil {
		return err
	}
	// Canvases are walked on their own, since one stands without an opportunity
	// file; one that shares an opportunity's key is read in right after it.
	canvases, err := parser.ParseAllOpportunityCanvases(dirs.Canvases)
	if err != nil {
		return err
	}
	unpaired := make(map[string]*domain.OpportunityCanvas, len(canvases))
	for _, c := range canvases {
		unpaired[c.OpportunityKey.Value] = c
	}
	for _, o := range opportunities {
		key := o.Key.Value
		fields := append([]Field{text(o.Name)}, bodyFields(o.Body)...)
		path := filepath.Join(dirs.Opportunities, key+".md")
		s.add(Entry{
			URI:    uri.Opportunity(key),
			Kind:   uri.KindOpportunity,
			Live:   true,
			Title:  o.DisplayName(),
			Fields: append(fields, metaFields(o.Meta)...),
			Path:   path,
			Line:   nameLine(path),
		})
		if canvas, ok := unpaired[key]; ok {
			addCanvas(s, dirs, canvas, o.DisplayName())
			delete(unpaired, key)
		}
	}
	for _, c := range canvases {
		if _, ok := unpaired[c.OpportunityKey.Value]; ok {
			addCanvas(s, dirs, c, c.OpportunityKey.Value)
		}
	}
	return nil
}

// addCanvas reads one canvas in, titled as its sheet is: by its opportunity's
// name, or by the key when no opportunity file shares it.
func addCanvas(s *Snapshot, dirs Dirs, c *domain.OpportunityCanvas, title string) {
	path := filepath.Join(dirs.Canvases, c.OpportunityKey.Value+".yaml")
	s.add(Entry{
		URI:    uri.OpportunityCanvas(c.OpportunityKey.Value),
		Kind:   uri.KindOpportunityCanvas,
		Live:   true,
		Title:  title,
		Fields: canvasFields(c),
		Path:   path,
		Line:   nameLine(path),
	})
}

// canvasFields names each sticky by the box it sits in, using the heading the
// sheet itself prints over that box.
func canvasFields(c *domain.OpportunityCanvas) []Field {
	var fields []Field
	for _, box := range c.Boxes() {
		fields = append(fields, listed(canvasLabelPrefix+box.Key, box.Items)...)
	}
	return append(fields, listed(LabelTerms, c.Ubiquitous)...)
}

func scanStoryMaps(s *Snapshot, dirs Dirs) error {
	maps, err := parser.ParseAllStoryMaps(dirs.USM)
	if err != nil {
		return err
	}
	opportunities, err := parser.ParseAllOpportunities(dirs.Opportunities)
	if err != nil {
		return err
	}
	domain.NewOpportunityOrder(opportunities).SortStoryMaps(maps)
	for _, m := range maps {
		path := filepath.Join(dirs.USM, m.OpportunityKey.Value+".yaml")
		s.add(Entry{
			URI:    uri.StoryMap(m.OpportunityKey.Value),
			Kind:   uri.KindStoryMap,
			Live:   true,
			Title:  m.DisplayName(),
			Fields: storyMapFields(m),
			Path:   path,
			Line:   nameLine(path),
		})
	}
	return nil
}

// storyMapFields walks the backbone in the order the board is read, each card
// named by the kind of sticky it is. A card that moved between steps reads as
// the move it is, because the step above it moved with it. The map's own name is
// a line only when it has one, as a mapping's is.
func storyMapFields(m *domain.StoryMap) []Field {
	var fields []Field
	if m.Name != "" {
		fields = append(fields, text(m.Name))
	}
	for _, r := range m.Releases {
		fields = append(fields, labelled(LabelRelease, r.DisplayName(0)))
	}
	for _, a := range m.Activities {
		fields = append(fields, labelled(LabelActivity, a.Name).keyed(a.Key))
		for _, step := range a.Steps {
			fields = append(fields, labelled(LabelStep, step.Name).keyed(step.Key))
			for _, card := range step.Stories {
				fields = append(fields, labelled(LabelStory, card.Name+releaseSuffix(card)).keyed(card.Key.Value))
			}
		}
	}
	return append(fields, listed(LabelTerms, m.Ubiquitous)...)
}

func releaseSuffix(card domain.StoryCard) string {
	if card.Release == "" {
		return ""
	}
	return " (" + card.Release + ")"
}

func scanStories(s *Snapshot, dirs Dirs) error {
	stories, err := parser.ParseAllStories(dirs.Stories)
	if err != nil {
		return err
	}
	for _, story := range stories {
		fields := append([]Field{text(story.Name)}, bodyFields(story.Body)...)
		if o := story.Opportunity.Value; o != "" {
			fields = append(fields, authored("opportunity", o))
		}
		path := filepath.Join(dirs.Stories, story.Key.Value+".md")
		s.add(Entry{
			URI:    uri.Story(story.Key.Value),
			Kind:   uri.KindStory,
			Live:   true,
			Title:  story.DisplayName(),
			Fields: append(fields, metaFields(story.Meta)...),
			Path:   path,
			Line:   nameLine(path),
		})
	}
	return nil
}

func scanTerms(s *Snapshot, dirs Dirs) error {
	terms, err := parser.ParseAllTerms(dirs.Ubiquitous)
	if err != nil {
		return err
	}
	for _, t := range terms {
		path := filepath.Join(dirs.Ubiquitous, t.Ctx, t.Key+".md")
		s.add(Entry{
			URI:    uri.Term(t.Ctx, t.Key),
			Kind:   uri.KindTerm,
			Live:   true,
			Title:  t.Name,
			Fields: slices.Concat([]Field{text(t.Name)}, bodyFields(t.Definition), bodyFields(t.Explanation)),
			Path:   path,
			Line:   nameLine(path),
		})
	}
	return nil
}

// scanDomainRules carries what the reports say of a domain rule: its name, the
// terms it is about, and the repositories holding it, each once. The file and line
// it is written on are left out, since they move without the rule changing. The
// file to open is the report that names it, the livt repository having no other.
func scanDomainRules(s *Snapshot, dirs Dirs) error {
	if dirs.Automations == "" {
		return nil
	}
	reports, err := collect.Load(dirs.Automations)
	if err != nil {
		return err
	}
	lines := make(map[string]map[string]int)
	for _, r := range reports.Codification().Rules() {
		// The reports disagreeing on a name are read in no order of their own.
		names := slices.Sorted(slices.Values(r.Names))
		var fields []Field
		for _, name := range names {
			fields = append(fields, text(name))
		}
		for _, term := range r.Terms {
			if ctx, key, ok := uri.ParseTerm(term); ok {
				term = uri.TermRef(ctx, key)
			}
			fields = append(fields, labelled(LabelTerms, term))
		}
		var repos []string
		for _, p := range r.Places {
			repos = append(repos, p.Repo)
		}
		slices.Sort(repos)
		// Places lead with the line that names the rule.
		path := filepath.Join(dirs.Automations, filepath.FromSlash(r.Places[0].Repo)+".json")
		if lines[path] == nil {
			lines[path] = domainRuleLines(path)
		}
		s.add(Entry{
			URI:    uri.DomainRule(r.Key),
			Kind:   uri.KindDomainRule,
			Live:   true,
			Title:  cmp.Or(strings.Join(names, " / "), r.Key),
			Fields: append(fields, listed(LabelRepository, slices.Compact(repos))...),
			Path:   path,
			Line:   lines[path][r.Key],
		})
	}
	return nil
}

// scanDesignRules carries what a rule's file says and nothing of where the
// implementation points at it, which is no part of what was decided.
func scanDesignRules(s *Snapshot, dirs Dirs) error {
	rules, err := parser.ParseAllDesignRules(dirs.DesignRules)
	if err != nil {
		return err
	}
	for _, r := range rules {
		fields := append([]Field{text(r.Name)}, listed(LabelInterface, r.Interfaces)...)
		if r.Purpose != "" {
			fields = append(fields, labelled(LabelPurpose, r.Purpose))
		}
		path := filepath.Join(dirs.DesignRules, r.Key+".yaml")
		s.add(Entry{
			URI:    uri.DesignRule(r.Key),
			Kind:   uri.KindDesignRule,
			Live:   true,
			Title:  cmp.Or(r.Name, r.Key),
			Fields: append(fields, listed(LabelBehavior, r.Behaviors)...),
			Path:   path,
			Line:   nameLine(path),
		})
	}
	return nil
}

// text is the item speaking for itself, with nothing named in front of it.
func text(value string) Field {
	return Field{Value: value}
}

// labelled is a field livt names and so translates.
func labelled(label, value string) Field {
	return Field{Label: label, Translate: true, Value: value}
}

// flag is a field that says something by being there at all. It carries no
// value, so the line reads as the word itself: gaining it is the change.
func flag(label string) Field {
	return Field{Label: label, Translate: true}
}

// authored is a field the livt repository named, which is not livt's to
// translate — a frontmatter key is the repository's own word.
func authored(label, value string) Field {
	return Field{Label: label, Value: value}
}

// listed renders a list field one line per item, so adding an item to it is one
// added line rather than a rewrite of the whole list.
func listed(label string, values []string) []Field {
	fields := make([]Field, 0, len(values))
	for _, v := range values {
		fields = append(fields, labelled(label, v))
	}
	return fields
}

func metaFields(meta []domain.MetaField) []Field {
	fields := make([]Field, 0, len(meta))
	for _, m := range meta {
		fields = append(fields, authored(m.Key, m.Value))
	}
	return fields
}

// bodyFields keeps prose line by line, so a reworded sentence diffs to that
// sentence. Blank lines at either end are dropped: they are how the file is
// laid out, not anything the record says.
func bodyFields(body string) []Field {
	trimmed := strings.Trim(body, "\n")
	if trimmed == "" {
		return nil
	}
	var fields []Field
	for _, line := range strings.Split(trimmed, "\n") {
		fields = append(fields, Field{Value: line, Prose: true})
	}
	return fields
}
