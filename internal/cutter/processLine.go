package cutter

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

func (c *Cutter) processLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		if errors.Is(err, io.EOF) {
			if line == "" {
				return "", err
			}

		} else {
			return "", fmt.Errorf("read string error: %w", err)
		}

	}

	line = strings.TrimSuffix(line, "\n")
	words := strings.Split(line, c.flags.FlagD)
	if len(words) == 1 {
		if c.flags.FlagS {
			return "", nil
		}
		return line, nil
	}

	res := line
	// обработка колонок
	if len(c.flags.FlagF) != 0 {
		flagsF, err := parseFlagF(c.flags.FlagF)
		if err != nil {
			return "", fmt.Errorf("process flagF error: %w", err)
		}
		reswords := processColumns(words, flagsF)
		res = strings.Join(reswords, c.flags.FlagD)
	}

	return res, nil

}
