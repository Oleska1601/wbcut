package main

import (
	"log"
	"wbcut/internal/cutter"
	"wbcut/internal/parser"
)

func main() {
	flags, files, err := parser.Parse()
	if err != nil {
		log.Fatalln(err)
	}
	cutter := cutter.New(flags, files)
	if err := cutter.Cut(); err != nil {
		log.Fatalln(err)
	}

}
