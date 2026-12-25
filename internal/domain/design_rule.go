package domain

// DesignRule is a rule kept at one interface the product is used through — a
// GUI, an MCP server, a CLI — whatever concept is on it at the time. It is
// written in the livt repository, in design-rules/{interface}.yaml, and
// belongs to no story and to no context.
//
// Interface is the name of the file holding the rule: a rule that holds at two
// interfaces is written in each file, and the file keeps the two apart. Key
// names the rule within its interface. Name says in a few words what the rule
// does, Purpose why in one sentence, and Promises what the interface keeps
// true to serve it, each a sentence that can be answered as kept or not.
type DesignRule struct {
	Interface string
	Key       string
	Name      string
	Purpose   string
	Promises  []string
}
