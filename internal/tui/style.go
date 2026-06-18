package tui

import (
	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
)

// fastMindStyle starts from Glamour's dark style and removes the literal
// "## ", "### ", … prefixes baked into H1–H6. Headings then rely on bold and
// colour alone instead of echoing the source markdown markers.
func fastMindStyle() ansi.StyleConfig {
	s := styles.DarkStyleConfig
	for _, h := range []*ansi.StyleBlock{&s.H1, &s.H2, &s.H3, &s.H4, &s.H5, &s.H6} {
		h.Prefix = ""
		h.Suffix = ""
	}
	return s
}
