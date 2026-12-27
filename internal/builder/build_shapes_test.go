package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/uri"
	"github.com/boykush/livt/internal/uri/uritest"
)

func TestEveryShapeOfALivtURIHasItsPlaceOnTheSite(t *testing.T) {
	root := t.TempDir()
	uritest.Write(t, root)
	b := Builder{
		OpportunitiesDir: filepath.Join(root, "opportunities"),
		CanvasesDir:      filepath.Join(root, "discoveries", "opportunity-canvases"),
		MappingsDir:      filepath.Join(root, "discoveries", "example-mappings"),
		StoriesDir:       filepath.Join(root, "stories"),
		USMDir:           filepath.Join(root, "discoveries", "usm"),
		UbiquitousDir:    filepath.Join(root, "ubiquitous"),
		DesignRulesDir:   filepath.Join(root, "design-rules"),
		AutomationsDir:   filepath.Join(root, "automations"),
		OutDir:           t.TempDir(),
	}
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}

	for _, shape := range uri.Shapes {
		raw := uritest.Fill(t, shape.Template)
		p, ok := shape.Parse(raw)
		if !ok {
			t.Errorf("%s does not read %s", shape.Template, raw)
			continue
		}
		file, anchor, _ := strings.Cut(shape.Page(p), "#")
		if _, err := os.Stat(filepath.Join(b.OutDir, filepath.FromSlash(file))); err != nil {
			t.Errorf("%s lands on %s, which the site does not have: %v", raw, file, err)
			continue
		}
		file, anchor = follow(t, b, file, anchor)
		if anchor != "" && !strings.Contains(readPage(t, b, file), `id="`+anchor+`"`) {
			t.Errorf("%s lands on %s#%s, and the page has no such place", raw, file, anchor)
		}
	}
}
