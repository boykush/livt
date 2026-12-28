package domain

// Term is a single ubiquitous language entry. Key is derived from the filename,
// Name is the display term. Definition is the Markdown text a list shows, and
// Explanation what helps a reader understand the concept beyond it, which only
// the term's own page shows.
//
// The definition is written in the frontmatter and the explanation in the body.
// A file with no definition in its frontmatter has it in the body instead, and
// no explanation; DefinitionInBody tells the two apart.
//
// Ctx is the context the term belongs to, taken from the directory holding it:
// ubiquitous/{ctx}/{key}.md is scoped to one context, ubiquitous/{key}.md holds
// across them and leaves Ctx empty. Cutting the context by directory is what
// makes the pair unique — the same Key can mean one thing at the root and
// another under a context, and the filesystem keeps the two files apart without
// livt having to police it.
type Term struct {
	Ctx              string
	Key              string
	Name             string
	Definition       string
	Explanation      string
	DefinitionInBody bool
}
