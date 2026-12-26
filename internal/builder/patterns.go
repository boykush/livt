package builder

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"

	"github.com/boykush/livt/internal/i18n"
)

// A PatternState is one state of a functional pattern, a part of the site
// that lets its reader do one thing, shown on a page of its own. The page
// runs the same template the site's pages use, so what Storybook shows is the
// part itself and cannot drift from it.
type PatternState struct {
	// Pattern names the pattern by what it lets the reader do, and State the
	// state shown. Both are path segments of the page written.
	Pattern, State string

	render func(set *template.Template, cat i18n.Catalog) (template.HTML, error)
}

// PatternStates lists every state shown. A pattern joins the list when it has
// states worth looking at apart from the pages it sits in.
func PatternStates() []PatternState {
	return []PatternState{
		narrowAList("by-opportunity", "opportunity", "label.opportunity", []string{"discovery-development-gap", "onboarding", "billing"}),
		narrowAList("by-context", "context", "label.context", []string{"bdd", "sales"}),
		narrowAList("by-interface", "interface", "label.interface", []string{"gui", "mcp", "cli"}),
		narrowAList("many-values", "opportunity", "label.opportunity", []string{
			"discovery-development-gap", "onboarding", "billing", "search", "notifications",
			"team-management", "import-and-export", "audit-log", "single-sign-on", "mobile",
		}),
		moveBetweenLists("every-kind", Sidebar{Mappings: 24, Opportunities: 3, StoryMaps: 3, Stories: 31, Terms: 14, DesignRules: 2, Tasks: 8}),
		moveBetweenLists("some-kinds", Sidebar{Mappings: 2, Stories: 5}),
		moveBetweenLists("nothing-yet", Sidebar{}),
	}
}

// narrowAList shows the filter bar above a few plain cards, one per value and
// one on no value, with the script that narrows them: the bar does nothing
// seen alone.
func narrowAList(state, param, label string, values []string) PatternState {
	return PatternState{Pattern: "narrow-a-list", State: state, render: func(set *template.Template, cat i18n.Catalog) (template.HTML, error) {
		text, err := cat.T(label)
		if err != nil {
			return "", err
		}
		var buf bytes.Buffer
		if err := set.ExecuteTemplate(&buf, "filter", newFilterView(param, text, values)); err != nil {
			return "", err
		}
		for _, value := range append(append([]string{}, values...), "") {
			on := []string{value}
			name := value
			if value == "" {
				on, name = nil, "—"
			}
			fmt.Fprintf(&buf, `<div data-filter-values="%s" class="bg-white rounded-lg border border-gray-200 px-5 py-4 mb-3 text-sm text-gray-700">%s</div>`,
				template.HTMLEscapeString(filterValuesJSON(on)), template.HTMLEscapeString(name))
		}
		if err := set.ExecuteTemplate(&buf, "filter-script", nil); err != nil {
			return "", err
		}
		return template.HTML(buf.String()), nil
	}}
}

// moveBetweenLists shows the side menu of a livt repository holding what sb
// counts.
func moveBetweenLists(state string, sb Sidebar) PatternState {
	// The lists are not written beside the page, so a link stays on it.
	sb.Prefix = "#"
	sb.LivtVersion, sb.Built = "v0.0.0", "2026-01-01 00:00 UTC"
	return PatternState{Pattern: "move-between-lists", State: state, render: func(set *template.Template, _ i18n.Catalog) (template.HTML, error) {
		var buf bytes.Buffer
		if err := set.ExecuteTemplate(&buf, "sidebar", sb); err != nil {
			return "", err
		}
		return template.HTML(buf.String()), nil
	}}
}

// The frame a pattern is shown in: the site's own head and background, and
// nothing else of a page.
var patternPage = template.Must(template.New("pattern").Parse(`<!DOCTYPE html>
<html lang="{{.Lang}}">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>livt - {{.Pattern}} / {{.State}}</title>
<script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="bg-gray-50 min-h-screen">
<main class="px-4 md:px-8 py-6 md:py-8 max-w-3xl">
{{.Body}}
</main>
</body>
</html>
`))

// WritePatternStates writes one page per state under dir, at
// {pattern}/{state}.html, with the site's labels in lang.
func WritePatternStates(dir string, lang i18n.Lang) error {
	set, cat := templates(lang), i18n.Of(lang)
	for _, state := range PatternStates() {
		body, err := state.render(set, cat)
		if err != nil {
			return fmt.Errorf("%s/%s: %w", state.Pattern, state.State, err)
		}
		code, err := cat.T("lang.code")
		if err != nil {
			return err
		}
		var page bytes.Buffer
		if err := patternPage.Execute(&page, struct {
			Lang, Pattern, State string
			Body                 template.HTML
		}{code, state.Pattern, state.State, body}); err != nil {
			return err
		}
		path := filepath.Join(dir, state.Pattern, state.State+".html")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, page.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}
