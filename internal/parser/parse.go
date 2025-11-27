package parser

import (
	"flag"
	"fmt"
)

// Flags represents command line flags for the cut utility
type Flags struct {
	FlagF []Range // fields flag
	FlagD string  // delimiter flag
	FlagS bool    // separated flag
}

// Parse parses command line arguments and returns flags with file list.
// It handles -f, -d, and -s flags according to cut utility specifications.
func Parse() (*Flags, []string, error) {
	flags := &Flags{}
	var flagF string
	flag.StringVar(&flagF, "f", "", "specify the numbers of fields (columns) to be showed")
	flag.StringVar(&flags.FlagD, "d", "\t", "use another delimiter instead of \\t")
	flag.BoolVar(&flags.FlagS, "s", false, "use only strings containing a delimiter")
	flag.Parse()

	if flagF != "" {
		ranges, err := parseFlagF(flagF)
		if err != nil {
			return nil, nil, fmt.Errorf("parse flagF: %w", err)
		}

		flags.FlagF = ranges
	}

	files := flag.Args()
	return flags, files, nil
}
