package domain

// DesignRule is a rule kept at one interface the product is used through — a
// GUI, an MCP server, a CLI — whatever concept is on it at the time. It is
// written in the livt repository, at design-rules/{interface}/{key}.md, and
// belongs to no story and to no context.
//
// Interface is taken from the directory holding the file, the way a term's
// context is: a rule that holds at two interfaces is written under each, and
// the directory keeps the two apart. Key is the filename, Name the rule's
// statement, and Body the Markdown beside it — why the rule is there.
type DesignRule struct {
	Interface string
	Key       string
	Name      string
	Body      string
}
