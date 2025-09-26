package cutter

func processColumns(words []string, parts []FlagF) []string {
	result := make([]string, cap(words))
	maxCol := len(words)
	used := make(map[int]struct{})
	for _, part := range parts {
		switch part.Type {
		case OpenEndType:
			for i := part.Start; i < maxCol; i++ {
				if _, ok := used[i]; !ok {
					result[i] = words[i]
					used[i] = struct{}{}
				}
			}

		default: // rangeType
			endVal := part.End
			if endVal >= maxCol {
				endVal = maxCol - 1
			}
			for i := part.Start; i <= endVal; i++ {
				if _, ok := used[i]; !ok {
					result[i] = words[i]
					used[i] = struct{}{}
				}
			}
		}
	}
	return cleanEmptyStrings(result)
}
