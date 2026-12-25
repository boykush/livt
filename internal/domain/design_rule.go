package domain

// DesignRule is a rule kept at one interface the product is used through — a
// GUI, an MCP server, a CLI — whatever concept is on it at the time. It is
// written in the livt repository, in design-rules/{interface}.yaml, and
// belongs to no story and to no context.
//
// Interface is the name of the file holding the rule: a rule that holds at two
// interfaces is written in each file, and the file keeps the two apart. Key
// names the rule within its interface. Name is the rule itself, a sentence
// that can be answered as kept or not, and Purpose says why in one sentence.
// Behaviors are optional: the finer things the rule lets a user do, each a
// sentence written from the user's side and kept like the rule itself, the
// same wherever the rule applies and hard to show in a component catalogue. What only one story shows stays in that story's example mapping.
type DesignRule struct {
	Interface string
	Key       string
	Name      string
	Purpose   string
	Behaviors []string
}
