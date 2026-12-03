package main

import (
	"sort"
)

func minCost(nums []int) int64 {
	n := len(nums)
	result := int64(nums[0] + nums[n-1])
	if n == 2 {
		return result
	}

	arr := nums[1 : n-1]
	sort.Ints(arr)
	curr := result
	for i := 0; i < n-3; i += 2 {
		curr += int64(arr[i] + arr[i+1])
		result = min(result, curr)
	}

	return result
}
