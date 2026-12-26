package domain

import "slices"

// DesignRule is a rule kept at an interface the product is used through — a
// GUI, an MCP server, a CLI — whatever concept is on it at the time. It is
// written in the livt repository, in design-rules/{key}.yaml, and belongs to
// no story and to no context.
//
// Key is the name of the file holding the rule. Interfaces are the interfaces
// it is kept at, each a label: a rule kept at two is one rule with both, since
// it says the same thing at each. Name is the rule itself, a sentence that can
// be answered as kept or not, and Purpose says why in one sentence. Behaviors
// are optional: the finer things the rule lets a user do, each a sentence
// written from the user's side and kept like the rule itself, the same
// wherever the rule applies and hard to show in a component catalogue. What
// only one story shows stays in that story's example mapping.
type DesignRule struct {
	Key        string
	Interfaces []string
	Name       string
	Purpose    string
	Behaviors  []string
}

// KeptAt reports whether the rule is kept at the interface.
func (r *DesignRule) KeptAt(iface string) bool {
	return slices.Contains(r.Interfaces, iface)
}
