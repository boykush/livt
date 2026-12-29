package builder

import (
	"fmt"

	"github.com/boykush/livt/internal/uri"
)

// backLink is the way back from a page. Text says that a list is one: the kind of
// resource alone reads as what the page itself is.
type backLink struct {
	Href string
	Text string
}

func newBackLink(href, text string) backLink { return backLink{Href: href, Text: text} }

// boardTitle names a board just outside the top left corner of its frame, as a
// whiteboard names a frame: on the board it would read as one more of its stickies.
type boardTitle struct {
	Name    string
	CopyURL copyURL
}

func newBoardTitle(name, href, key string) boardTitle {
	return boardTitle{Name: name, CopyURL: newCopyPageURL(href, key)}
}

// pageSubject is the one resource a page is about, at the head of the page in
// the colour of its kind. Ctx is the context a term is scoped to.
type pageSubject struct {
	Name    string
	CopyURL copyURL
	Ctx     string
	Diff    *diffMarkView
	Face    string
	Text    string
}

func newPageSubject(kind uri.Kind, name, href, key, ctx string, diff *diffMarkView) (pageSubject, error) {
	subject := pageSubject{Name: name, Ctx: ctx, Diff: diff}
	label := ""
	switch kind {
	case uri.KindStory:
		subject.Face, subject.Text, label = "bg-yellow-100 border-yellow-400", "text-yellow-900", "text-yellow-700"
	case uri.KindOpportunity:
		subject.Face, subject.Text, label = "bg-orange-100 border-orange-400", "text-orange-900", "text-orange-700"
	case uri.KindTerm:
		subject.Face, subject.Text, label = "bg-pink-100 border-pink-400", "text-pink-900", "text-pink-700"
	default:
		return pageSubject{}, fmt.Errorf("no colour for a page about a %q", kind)
	}
	subject.CopyURL = newCopyURL(href, key, "text-xs "+label)
	return subject, nil
}
