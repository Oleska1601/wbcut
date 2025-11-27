package app

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/Oleska1601/wbcut/internal/cutter"
	"github.com/Oleska1601/wbcut/internal/parser"
)

// Run executes the cut utility with provided flags and files.
// It processes input from files or stdin and writes results to stdout.
func Run(flags *parser.Flags, args []string) {
	cutter := cutter.New(flags)

	var reader io.Reader
	if len(args) == 0 {
		reader = os.Stdin
	} else {
		files, err := openFiles(args)
		defer closeFiles(files)
		if err != nil {
			log.Fatalln(fmt.Errorf("openFiles: %w", err))
		}

		reader = getReader(files)
	}

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		inputLine := scanner.Text()
		line := cutter.Cut(inputLine)
		if line != "" {
			fmt.Println(line)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalln("scanner error: %w", err)
	}

}
