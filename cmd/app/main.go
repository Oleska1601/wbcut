package main

import (
	"log"

	"github.com/Oleska1601/wbcut/internal/app"
	"github.com/Oleska1601/wbcut/internal/parser"
)

func main() {
	flags, files, err := parser.Parse()
	if err != nil {
		log.Fatalln("parser.Parse: %w", err)
	}

	app.Run(flags, files)
}
