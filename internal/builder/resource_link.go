package builder

import (
	"fmt"

	"github.com/boykush/livt/internal/uri"
)

// resourceLink is a link to a livt resource with a face of its own, for where
// it is not text: the resource-chip partial draws it in a list, resource-button
// on a page. On a board resource-sticky draws the resource itself, to be read
// there, with a pageLink on it to the page at Href.
//
// Label is the kind of resource it leads to, left out where the place has said
// it already. Name is what the destination is called, left out only where it has
// no name of its own: a canvas or a dashboard is its opportunity's, and an
// example mapping its story's.
type resourceLink struct {
	Label string
	Name  string
	Href  string
	// Face is the colour of the kind, and Href is empty for a resource with no
	// page, which wears the same colour without being a link.
	Face      string
	LabelFace string
	// Class is the text of a sticky and the room around it, which follow the
	// sticky's part on its board.
	Class string
	// Term is the name of the term a domain rule is about.
	Term string
}

// resourceFace is one kind's colour: at rest, under the pointer, and on the kind's
// own name where that stands above the destination's.
type resourceFace struct{ rest, hover, label string }

// resourceFaces is the colour a link to each kind of resource wears.
// stickyFaces is the same for a sticky, whose fill is the deeper one of a board,
// and which does not answer the pointer: only the pageLink on it does.
var resourceFaces = map[uri.Kind]resourceFace{
	uri.KindOpportunity:       {"bg-orange-50 text-orange-700 border-orange-200", "hover:bg-orange-100", "text-orange-600"},
	uri.KindOpportunityCanvas: {"bg-orange-50 text-orange-700 border-orange-200", "hover:bg-orange-100", "text-orange-600"},
	uri.KindStoryMap:          {"bg-purple-50 text-purple-700 border-purple-200", "hover:bg-purple-100", "text-purple-600"},
	uri.KindStory:             {"bg-yellow-50 text-yellow-800 border-yellow-200", "hover:bg-yellow-100", "text-yellow-700"},
	uri.KindMapping:           {"bg-blue-50 text-blue-700 border-blue-200", "hover:bg-blue-100", "text-blue-600"},
}

var stickyFaces = map[uri.Kind]resourceFace{
	uri.KindOpportunity: {rest: "bg-orange-100 border-orange-400", label: "text-orange-700"},
	uri.KindStory:       {rest: "bg-yellow-100 border-yellow-400", label: "text-yellow-800"},
	uri.KindDesignRule:  {rest: "bg-teal-50 border-teal-400", label: "text-teal-700"},
	kindDomainRule:      {rest: "bg-slate-100 border-slate-400", label: "text-slate-600"},
}

// kindDomainRule is no kind of livt URI: a domain rule is read from the
// implementation, and is shown on the page of its term.
const kindDomainRule uri.Kind = "domain rule"

func newResourceLink(kind uri.Kind, label, name, href string) (resourceLink, error) {
	return faced(resourceFaces, kind, resourceLink{Label: label, Name: name, Href: href})
}

// newHeadSticky is a sticky at the head of a board, saying what the board is for.
func newHeadSticky(kind uri.Kind, label, name, href string) (resourceLink, error) {
	return faced(stickyFaces, kind, resourceLink{Label: label, Name: name, Href: href, Class: "p-3 font-bold text-gray-800"})
}

// newStoryCardSticky is one story among those of a story map. A card with a key
// leaves room for the key in its corner.
func newStoryCardSticky(card storyMapViewStory) (resourceLink, error) {
	class := "p-3 text-sm text-gray-700"
	if card.Key != "" {
		class = "p-3 pb-6 text-sm text-gray-700"
	}
	return faced(stickyFaces, uri.KindStory, resourceLink{Name: card.Name, Href: card.Path, Class: class})
}

// newPremiseSticky is a rule that the rules below it on an example mapping rest on.
func newPremiseSticky(premise boardPremise, label string) (resourceLink, error) {
	kind := uri.KindDesignRule
	if premise.Domain {
		kind = kindDomainRule
	}
	return faced(stickyFaces, kind, resourceLink{
		Label: label, Name: premise.Name, Href: premise.Href, Term: premise.Term,
		// As tall as its row, so that every arrow starts at a sticky's foot.
		Class: "h-full p-3 text-sm text-gray-800",
	})
}

func faced(faces map[uri.Kind]resourceFace, kind uri.Kind, link resourceLink) (resourceLink, error) {
	face, ok := faces[kind]
	if !ok {
		return resourceLink{}, fmt.Errorf("no colour for a link to a %q", kind)
	}
	link.Face, link.LabelFace = face.rest, face.label
	if link.Href != "" && face.hover != "" {
		link.Face += " " + face.hover + " transition"
	}
	return link, nil
}
