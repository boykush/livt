package builder

import (
	"strings"

	"github.com/boykush/livt/internal/uri"
)

// boardLink is a way from one place on a board to another on the same board, as a
// sticky of its own beside what it starts from, the way a whiteboard links two
// places. A page of its own is never where it leads: that is a sourceLink's.
//
// Label is the kind of what it leads to. Name is what that is called, left out
// where it is called what the sticky beside this one says already: an example
// mapping is its story's, and a canvas its opportunity's.
type boardLink struct {
	Label     string
	Name      string
	Href      string
	Face      string
	LabelFace string
}

const boardLinkFocus = "focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-violet-600"

func newBoardLink(kind uri.Kind, label, name, href string) (boardLink, error) {
	link, err := faced(boardLinkFaces, kind, resourceLink{Href: href})
	return boardLink{Label: label, Name: name, Href: href, Face: link.Face + " " + boardLinkFocus, LabelFace: link.LabelFace}, err
}

// boardLinkFaces is the colour of a link to each kind of frame, the deeper one a
// board's stickies wear.
var boardLinkFaces = map[uri.Kind]resourceFace{
	uri.KindOpportunityCanvas: {"bg-orange-100 border-orange-400", "hover:bg-orange-200", "text-orange-700"},
	uri.KindStoryMap:          {"bg-purple-100 border-purple-400", "hover:bg-purple-200", "text-purple-700"},
	uri.KindMapping:           {"bg-blue-100 border-blue-400", "hover:bg-blue-200", "text-blue-700"},
}

// as is the link held in one state, for showing it: "hover:" or "focus-visible:".
func (l boardLink) as(state string) boardLink {
	l.Face = strings.ReplaceAll(l.Face, state, "")
	return l
}
