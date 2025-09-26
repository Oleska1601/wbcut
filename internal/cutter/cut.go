package cutter

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"wbcut/internal/parser"
)

type Cutter struct {
	flags *parser.Flags
	files []string
}

func New(flags *parser.Flags, files []string) *Cutter {
	return &Cutter{
		flags: flags,
		files: files,
	}
}

func (c *Cutter) Cut() error {
	var reader *bufio.Reader
	if len(c.files) == 0 {
		reader = bufio.NewReader(os.Stdin)
		for {
			res, err := c.processLine(reader)
			if err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				return err
			}
			fmt.Println(res)
		}
	} else {
		for _, f := range c.files {
			res, err := c.processFile(f)
			if err != nil {
				return err
			}
			if len(c.files) > 1 {
				for _, r := range res {
					fmt.Printf("%s:%s\n", f, r)
				}
			} else {
				for _, r := range res {
					fmt.Println(r)
				}
			}
		}
	}
	return nil
}
