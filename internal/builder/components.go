package builder

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"

	"github.com/boykush/livt/internal/i18n"
)

// A ComponentState is one state of a UI component, a part the site's pages
// share, shown on a page of its own. The page runs the same template the
// site's pages use, so what Storybook shows is the component itself and cannot
// drift from it.
type ComponentState struct {
	// Component names the component, and State the state shown. Both are path
	// segments of the page written.
	Component, State string
	// Wide gives the component the whole width of the window, for one that a
	// page does not keep to a column of text.
	Wide bool

	render func(set *template.Template, cat i18n.Catalog) (template.HTML, error)
}

// ComponentStates lists every state shown. A component joins the list when it
// has states worth looking at apart from the pages it sits in.
func ComponentStates() []ComponentState {
	return []ComponentState{
		exampleMappingState("board"),
		exampleMappingState("list"),
		filterState("by-opportunity", "opportunity", "label.opportunity", []string{"discovery-development-gap", "onboarding", "billing"}),
		filterState("by-context", "context", "label.context", []string{"bdd", "sales"}),
		filterState("by-interface", "interface", "label.interface", []string{"gui", "mcp", "cli"}),
		filterState("many-values", "opportunity", "label.opportunity", []string{
			"discovery-development-gap", "onboarding", "billing", "search", "notifications",
			"team-management", "import-and-export", "audit-log", "single-sign-on", "mobile",
		}),
		sideMenuState("every-kind", Sidebar{Mappings: 24, Opportunities: 3, StoryMaps: 3, Stories: 31, Terms: 14, DesignRules: 2, Tasks: 8}),
		sideMenuState("some-kinds", Sidebar{Mappings: 2, Stories: 5}),
		sideMenuState("nothing-yet", Sidebar{}),
	}
}

// filterState shows the filter bar above a few plain cards, one per value and
// one on no value, with the script that narrows them: the bar does nothing
// seen alone.
func filterState(state, param, label string, values []string) ComponentState {
	return ComponentState{Component: "filter", State: state, render: func(set *template.Template, cat i18n.Catalog) (template.HTML, error) {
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

// sideMenuState shows the side menu of a livt repository holding what sb
// counts.
func sideMenuState(state string, sb Sidebar) ComponentState {
	// The lists are not written beside the page, so a link stays on it.
	sb.Prefix = "#"
	sb.LivtVersion, sb.Built = "v0.0.0", "2026-01-01 00:00 UTC"
	return ComponentState{Component: "side-menu", State: state, render: func(set *template.Template, _ i18n.Catalog) (template.HTML, error) {
		// The menu is as tall as the window and sits at its edge, so it gives
		// up the page's padding, which would push its foot out of sight.
		var buf bytes.Buffer
		buf.WriteString(`<div class="-mx-4 md:-mx-8 -my-6 md:-my-8">`)
		if err := set.ExecuteTemplate(&buf, "sidebar", sb); err != nil {
			return "", err
		}
		buf.WriteString(`</div>`)
		return template.HTML(buf.String()), nil
	}}
}

// The frame a component is shown in: the site's own head and background, and
// nothing else of a page.
var componentPage = template.Must(template.New("component").Parse(`<!DOCTYPE html>
<html lang="{{.Lang}}">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>livt - {{.Component}} / {{.State}}</title>
<script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="bg-gray-50 min-h-screen">
<main class="px-4 md:px-8 py-6 md:py-8{{if not .Wide}} max-w-3xl{{end}}">
{{.Body}}
</main>
</body>
</html>
`))

// WriteComponentStates writes one page per state under dir, at
// {component}/{state}.html, with the site's labels in lang.
func WriteComponentStates(dir string, lang i18n.Lang) error {
	set, cat := templates(lang), i18n.Of(lang)
	for _, state := range ComponentStates() {
		body, err := state.render(set, cat)
		if err != nil {
			return fmt.Errorf("%s/%s: %w", state.Component, state.State, err)
		}
		code, err := cat.T("lang.code")
		if err != nil {
			return err
		}
		var page bytes.Buffer
		if err := componentPage.Execute(&page, struct {
			Lang, Component, State string
			Wide                   bool
			Body                   template.HTML
		}{code, state.Component, state.State, state.Wide, body}); err != nil {
			return err
		}
		path := filepath.Join(dir, state.Component, state.State+".html")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, page.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}
