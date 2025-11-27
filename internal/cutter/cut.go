package cutter

import (
	"strings"

	"github.com/Oleska1601/wbcut/internal/parser"
)

// Cutter represents a text cutter that extracts specified fields from input lines.
type Cutter struct {
	flags *parser.Flags
}

// New creates a new Cutter instance with the provided flags.
func New(flags *parser.Flags) *Cutter {
	return &Cutter{
		flags: flags,
	}
}

// Cut processes a single input line and returns the extracted fields.
// It splits the line by delimiter, applies field selection rules,
// and joins the result back using the same delimiter.
func (c *Cutter) Cut(inputLine string) string {
	words := strings.Split(inputLine, c.flags.FlagD)
	if len(words) == 1 && c.flags.FlagS {
		return ""
	}

	if c.flags.FlagF != nil {
		words = applyRanges(words, c.flags.FlagF)
	}

	line := strings.Join(words, c.flags.FlagD)

	return line
}
