// Package comment holds what livt knows about a comment line in any language.
// livt reads marked lines and never the code around them, and it keeps no list
// of languages or of their comment syntaxes. All it has is this: on a marked
// line, only symbols and spaces stand before the marker and after what the
// marker carries.
package comment

// Lead is what may precede a marker: anything but a letter, a digit, an
// underscore, a double quote or a backtick. So whatever a language opens a
// comment with is taken, and a marker inside code or prose (after a word, in a
// string literal, quoted in backticks) is not read as a mark.
const Lead = "^[^\\pL\\pN_\"`]*"

// Tail is what may follow the last thing a marker carries, under the same
// rule: whatever closes a comment on the same line, and nothing that reads as
// text.
const Tail = "[^\\pL\\pN_\"`]*$"
