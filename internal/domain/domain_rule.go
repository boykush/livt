package domain

// DomainRule is a rule the domain code itself promises, about something the
// ubiquitous language names.
// It lives in the implementation and is only read here: every field is
// gathered from the reports the implementation repositories push, and nothing
// in the livt repository can change one.
type DomainRule struct {
	// Key says which rule this is. Every line carrying it, in any
	// repository, is gathered into this one rule.
	Key string
	// Names are the names the naming lines give it, each once. One is what a
	// rule is meant to have. None means every line only points at it, and
	// more than one means two lines disagree; both are shown as they are
	// rather than settled here, since the implementation is the source.
	Names []string
	// Terms are the livt URIs of the terms any of its lines points at.
	Terms []string
	// Places are the lines it was read from, the naming ones first.
	Places []DomainRulePlace
}

// DomainRulePlace is one line of an implementation repository carrying the
// rule's key. Named marks the line that also gives the rule its name, which is
// the place to go to read or change it.
type DomainRulePlace struct {
	Automation
	Named bool
}
