package cutter

import "github.com/Oleska1601/wbcut/internal/parser"

func applyRanges(fields []string, ranges []parser.Range) []string {
	used := make(map[int]struct{})
	for _, r := range ranges {
		if r.End == -1 { // N- case
			for i := r.Start; i < len(fields); i++ {
				used[i] = struct{}{}
			}
		} else { // N, N-M, -N cases
			for i := r.Start; i <= r.End && i < len(fields); i++ {
				used[i] = struct{}{}
			}
		}
	}
	var result []string
	for i := 0; i < len(fields); i++ {
		if _, exists := used[i]; exists {
			result = append(result, fields[i])
		}
	}

	return result
}
