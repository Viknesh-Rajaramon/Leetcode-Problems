package main

import (
	"sort"
)

func minDeletion(s string, k int) int {
	freq := make(map[rune]int)
	for _, ch := range s {
		freq[ch]++
	}

	counts := make([]int, 0)
	for _, count := range freq {
		counts = append(counts, count)
	}

	sort.Ints(counts)
	result := 0
	for i := range len(counts) - k {
		result += counts[i]
	}

	return result
}
