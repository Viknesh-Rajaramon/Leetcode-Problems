package main

import (
	"sort"
)

func toggleLightBulbs(bulbs []int) []int {
	s := make(map[int]bool)
	for _, bulb := range bulbs {
		if s[bulb] {
			delete(s, bulb)
		} else {
			s[bulb] = true
		}
	}

	result := make([]int, 0)
	for bulb := range s {
		result = append(result, bulb)
	}

	sort.Ints(result)
	return result
}
