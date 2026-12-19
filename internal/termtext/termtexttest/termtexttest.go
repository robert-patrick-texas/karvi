// Package termtexttest holds a value from outside karvi for the tests of the
// places that show one through termtext.Visible.
package termtexttest

// Hostile holds an ESC sequence, a CR, a line break with two spaces after it,
// and U+009B, which a terminal reads as ESC [. Shown is Hostile as
// termtext.Visible writes it.
const (
	Hostile = "rtr\x1b[31m\r\n  " + string(rune(0x9b)) + "1"
	Shown   = `rtr\x1b[31m\r\n  \` + `u009b1`
)
