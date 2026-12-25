// Package comment holds what livt knows about a comment line in any language.
// livt reads marked lines and never the code around them, so this is all the
// syntax it has: what may stand before a marker.
package comment

// Lead is what may precede a marker: whitespace and the punctuation every
// language starts a comment with. Word characters are excluded so a marker
// written inside code — a string literal, a constant — is not read as a mark.
const Lead = `^[\s/#*;%!<>'()\-]*`
