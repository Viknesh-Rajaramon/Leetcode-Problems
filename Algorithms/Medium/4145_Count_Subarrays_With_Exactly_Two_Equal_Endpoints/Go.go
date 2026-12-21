package main

func countSubarrays(nums []int) int {
	s := make(map[int]bool)
	for _, num := range nums {
		s[num] = true
	}

	return len(nums) - len(s)
}
