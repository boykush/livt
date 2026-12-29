package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The class names of the theme mean nothing on a page that does not load it.
func TestPagesUsingTheThemeLoadIt(t *testing.T) {
	root, out := filepath.Join("..", ".."), t.TempDir()
	b := Builder{
		OpportunitiesDir: filepath.Join(root, "opportunities"),
		CanvasesDir:      filepath.Join(root, "discoveries", "opportunity-canvases"),
		MappingsDir:      filepath.Join(root, "discoveries", "example-mappings"),
		StoriesDir:       filepath.Join(root, "stories"),
		USMDir:           filepath.Join(root, "discoveries", "usm"),
		UbiquitousDir:    filepath.Join(root, "ubiquitous"),
		DesignRulesDir:   filepath.Join(root, "design-rules"),
		AutomationsDir:   filepath.Join(root, "automations"),
		OutDir:           out,
	}
	if err := b.Build(); err != nil {
		t.Fatal(err)
	}
	used := 0
	err := filepath.WalkDir(out, func(path string, _ os.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".html" {
			return err
		}
		content, err := os.ReadFile(path)
		page := string(content)
		if err != nil || !strings.Contains(page, `sticky-corner`) && !strings.Contains(page, `bg-sticky-`) {
			return err
		}
		used++
		if !strings.Contains(page, "tailwind.config") {
			t.Errorf("%s uses the theme without loading it", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if used == 0 {
		t.Error("no page uses the theme")
	}
}
