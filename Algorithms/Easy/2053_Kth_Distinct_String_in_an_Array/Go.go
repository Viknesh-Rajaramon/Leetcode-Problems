package main

func kthDistinct(arr []string, k int) string {
	counts := make(map[string]int)
	for _, word := range arr {
		counts[word]++
	}

	for _, word := range arr {
		if counts[word] == 1 {
			k--
			if k == 0 {
				return word
			}
		}
	}

	return ""
}
