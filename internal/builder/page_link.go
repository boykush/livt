package builder

import "strings"

// pageLink leads out of a board, from a sticky to the page of what the sticky
// names. The sticky is read on the board, so it is no link itself: only a small
// mark on it is. A place on the same board is never where it leads: that is a
// stickyLink's.
type pageLink struct {
	Href string
	// Name is what the page is about, said to a reader who cannot see the sticky.
	Name string
	Face string
}

const pageLinkFace = "text-gray-500 hover:bg-white hover:text-gray-900 " +
	"focus-visible:outline focus-visible:outline-2 focus-visible:outline-violet-600"

func newPageLink(href, name string) pageLink {
	return pageLink{Href: href, Name: name, Face: pageLinkFace}
}

// as is the link held in one state, for showing it: "hover:" or "focus-visible:".
func (l pageLink) as(state string) pageLink {
	l.Face = strings.ReplaceAll(l.Face, state, "")
	return l
}
