package builder

import (
	"io"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/uri"
)

// readFrame is a canvas, a story map or an example mapping as its board draws it:
// the frame that the page of its own leads to.
func readFrame(t *testing.T, b Builder, page string) string {
	t.Helper()
	to, at := follow(t, b, page, "")
	_, frame, ok := strings.Cut(readPage(t, b, to), `<section id="`+at+`"`)
	if !ok {
		t.Fatalf("%s leads to %s#%s, which is no frame", page, to, at)
	}
	frame, _, _ = strings.Cut(frame, `class="frame-name"`)
	return frame
}

// renderMapping draws an example mapping by itself, as it lies in its frame with
// the board's legend. Its stickies have the ids they have there, less the frame's.
func renderMapping(w io.Writer, lang i18n.Lang, bd board, name, storyPath string, ubiquitous []termCard, diff *diffMarkView, marks map[string]*diffMarkView) error {
	var html strings.Builder
	if err := renderParts(&html, lang, newMappingView(bd, name, storyPath, ubiquitous, diff, marks), "theme", "mapping-style", "mapping-legend", "mapping-wall"); err != nil {
		return err
	}
	frame := uri.FrameAnchor(uri.KindMapping, bd.Mapping.StoryKey.Value)
	_, err := io.WriteString(w, strings.ReplaceAll(html.String(), `id="`+frame+`-`, `id="`))
	return err
}

func renderStoryMap(w io.Writer, lang i18n.Lang, view storyMapView) error {
	return renderParts(w, lang, view, "story-map-legend", "story-map-wall")
}

func renderParts(w io.Writer, lang i18n.Lang, dot any, parts ...string) error {
	for _, part := range parts {
		if err := templates(lang).ExecuteTemplate(w, part, dot); err != nil {
			return err
		}
	}
	return nil
}
