package display

import "strings"

// Cell is a piece of a laid-out line: its text, then spaces to Width,
// which stay plain. Role colours the text: label, warning, error, muted,
// target, or address (LineStyle's colours); "" leaves it plain.
type Cell struct {
	Text  string
	Width int
	Role  string
}

// Cells writes cells in turn, each text in its role's colour, bold for a
// label, an error, and RoleBold's roles, and its fill plain; the line is
// trimmed at its right.
func (s LineStyle) Cells(cells ...Cell) string {
	var b strings.Builder
	for _, c := range cells {
		bold := c.Role == "label" || c.Role == "error" || RoleBold(c.Role)
		b.WriteString(ANSIStyle(c.Text, s.colour(c.Role), s.Enabled, bold))
		if fill := c.Width - VisibleWidth(c.Text); fill > 0 {
			b.WriteString(strings.Repeat(" ", fill))
		}
	}
	return strings.TrimRight(b.String(), " ")
}

// colour is role's colour in s; "" for a role it has none for.
func (s LineStyle) colour(role string) string {
	switch role {
	case "label":
		return s.Label
	case "warning":
		return s.Warning
	case "error":
		return s.Error
	case "muted":
		return s.Muted
	case "target":
		return s.Target
	case "address":
		return s.Address
	}
	return ""
}

// WrapWords puts words on lines, one space between, each line as full as
// it goes within room cells; a word wider than room stands alone. None
// for no words.
func WrapWords(words []string, room int) [][]string {
	var lines [][]string
	width := 0
	for _, word := range words {
		w := VisibleWidth(word)
		if len(lines) == 0 || width+1+w > room {
			lines, width = append(lines, []string{word}), w
			continue
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], word)
		width += 1 + w
	}
	return lines
}
