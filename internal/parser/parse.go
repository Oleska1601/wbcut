package parser

import (
	"flag"
)

type Flags struct {
	FlagF string // fields flag
	FlagD string // delimiter flag
	FlagS bool   // separated flag
}

func Parse() (*Flags, []string, error) {
	flags := &Flags{}
	flag.StringVar(&flags.FlagF, "f", "", "specify the numbers of fields (columns) to be showed")
	flag.StringVar(&flags.FlagD, "d", "\t", "use another delimiter instead of \\t")
	flag.BoolVar(&flags.FlagS, "s", false, "use only strings containing a delimiter")
	flag.Parse()

	files := flag.Args()
	return flags, files, nil
}
