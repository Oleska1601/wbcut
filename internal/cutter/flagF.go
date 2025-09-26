package cutter

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type FieldType string

const (
	OpenEndType FieldType = "open_end"
	RangeType   FieldType = "range"
)

type FlagF struct {
	Type  FieldType
	Start int
	End   int
}

func newFlagF(fieldType FieldType, start, end int) FlagF {
	return FlagF{
		Type:  fieldType,
		Start: start,
		End:   end,
	}

}

func parseFlagF(flagF string) ([]FlagF, error) {
	sl := strings.Split(flagF, ",")
	var res []FlagF
	for _, v := range sl {
		var curFlagF FlagF
		dashIdx := strings.Index(v, "-")
		if dashIdx == -1 { // отд число
			vInt, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("invalid number '%s", v)
			}
			if vInt == 0 {
				return nil, errors.New("fields should be numbered from 1")
			}
			curFlagF = newFlagF(RangeType, vInt-1, vInt-1)
		} else if dashIdx == 0 {
			vInt, err := strconv.Atoi(v[1:])
			if err != nil {
				return nil, fmt.Errorf("invalid number '%s'", v)
			}
			if vInt <= 0 {
				return nil, errors.New("fields should be numbered from 1")
			}

			curFlagF = newFlagF(RangeType, 0, vInt-1)

		} else if dashIdx == len(v)-1 { // 5-
			vInt, err := strconv.Atoi(v[:len(v)-1])
			if err != nil {
				return nil, fmt.Errorf("invalid number '%s'", v)
			}
			if vInt <= 0 {
				return nil, errors.New("fields should be numbered from 1")
			}
			curFlagF = newFlagF(OpenEndType, vInt-1, 0)

		} else {
			parts := strings.Split(v, "-")
			if len(parts) > 2 {
				return nil, fmt.Errorf("range should consist of 2 numbers")
			}
			vIntStart, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, fmt.Errorf("invalid number '%s'", v)
			}
			vIntEnd, err := strconv.Atoi(parts[1])
			if err != nil {
				return nil, fmt.Errorf("invalid number '%s'", v)
			}
			if vIntStart == 0 || vIntEnd == 0 {
				return nil, errors.New("fields should be numbered from 1")
			}
			if vIntStart > vIntEnd {
				curFlagF = newFlagF(OpenEndType, vIntStart-1, 0)
			} else {
				curFlagF = newFlagF(RangeType, vIntStart-1, vIntEnd-1)
			}
		}

		res = append(res, curFlagF)
	}
	return res, nil
}
