package cutter

func cleanEmptyStrings(result []string) []string {
	var cleaned []string
	for _, s := range result {
		if len(s) > 0 {
			cleaned = append(cleaned, s)
		}
	}
	return cleaned
}
