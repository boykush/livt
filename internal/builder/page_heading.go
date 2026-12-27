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

// boardBar is the bar at the top of a board, the only place that says which
// board it is: a title on the board would read as one more of its stickies.
type boardBar struct {
	Back    backLink
	Name    string
	CopyURL copyURL
	Diff    *diffMarkView
}

// newBoardBar takes the board's mark last, and none for a board that carries it
// on a sticky.
func newBoardBar(back backLink, name, href, key string, diff ...*diffMarkView) boardBar {
	bar := boardBar{Back: back, Name: name, CopyURL: newCopyPageURL(href, key)}
	if len(diff) > 0 {
		bar.Diff = diff[0]
	}
	return bar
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
