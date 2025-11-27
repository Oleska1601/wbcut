package parser

import (
	"fmt"
	"strconv"
	"strings"
)

// Range represents a field range specification for the cut utility.
// Start and End are zero-based indices, where End = -1 means "to the end".
type Range struct {
	Start int
	End   int
}

func parseSingleRange(part string) (*Range, error) {
	switch {
	case !strings.Contains(part, "-"):
		// Одиночное число
		num, err := strconv.Atoi(part)
		if err != nil || num < 1 {
			return nil, fmt.Errorf("invalid field number: %s", part)
		}
		return &Range{Start: num - 1, End: num - 1}, nil

	case strings.HasPrefix(part, "-"):
		// -N (с начала до N)
		num, err := strconv.Atoi(part[1:])
		if err != nil || num < 1 {
			return nil, fmt.Errorf("invalid range: %s", part)
		}
		return &Range{Start: 0, End: num - 1}, nil

	case strings.HasSuffix(part, "-"):
		num, err := strconv.Atoi(part[:len(part)-1])
		if err != nil || num < 1 {
			return nil, fmt.Errorf("invalid range: %s", part)
		}
		return &Range{Start: num - 1, End: -1}, nil // -1 означает "до конца"

	default:
		nums := strings.Split(part, "-")
		if len(nums) != 2 {
			return nil, fmt.Errorf("invalid range format: %s", part)
		}

		start, err1 := strconv.Atoi(strings.TrimSpace(nums[0]))
		end, err2 := strconv.Atoi(strings.TrimSpace(nums[1]))
		if err1 != nil || err2 != nil || start < 1 || end < 1 {
			return nil, fmt.Errorf("invalid range numbers: %s", part)
		}

		if start > end {
			return nil, fmt.Errorf("invalid range: start > end: %s", part)
		}

		return &Range{Start: start - 1, End: end - 1}, nil
	}
}

func parseFlagF(flagF string) ([]Range, error) {
	parts := strings.Split(flagF, ",")
	ranges := make([]Range, 0, len(parts))

	for _, part := range parts {
		r, err := parseSingleRange(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}

		ranges = append(ranges, *r)
	}

	return ranges, nil
}

func applyRanges(fields []string, ranges []Range) []string {
	var result []string
	used := make(map[int]struct{})
	for _, r := range ranges {
		if r.End == -1 { // N- case
			for i := r.Start; i < len(fields); i++ {
				if _, exists := used[i]; !exists {
					result = append(result, fields[i])
					used[i] = struct{}{}
				}
			}
		} else { // N, N-M, -N cases
			for i := r.Start; i <= r.End && i < len(fields); i++ {
				if _, exists := used[i]; !exists {
					result = append(result, fields[i])
					used[i] = struct{}{}
				}
			}
		}
	}
	return result
}
