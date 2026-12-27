package builder

import (
	"fmt"

	"github.com/boykush/livt/internal/uri"
)

// boardPreview is a board shown small in a list of boards, drawn by the
// board-preview partial. Src is the board's own page, so the preview is always
// what the page shows.
type boardPreview struct {
	Class string
	Src   string
}

func newBoardPreview(kind uri.Kind, src string) (boardPreview, error) {
	switch kind {
	case uri.KindMapping:
		return boardPreview{Class: "board-preview-mapping", Src: src}, nil
	case uri.KindStoryMap:
		return boardPreview{Class: "board-preview-story-map", Src: src}, nil
	}
	return boardPreview{}, fmt.Errorf("a list of %q has no board preview", kind)
}
