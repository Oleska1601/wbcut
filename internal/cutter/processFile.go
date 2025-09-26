package cutter

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

func (c *Cutter) processFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open file '%s' error: :%w", filename, err)
	}
	var res []string
	reader := bufio.NewReader(file)
	for {
		resLine, err := c.processLine(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		res = append(res, resLine)
	}
	return res, nil
}
