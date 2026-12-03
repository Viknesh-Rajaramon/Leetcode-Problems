package main

import (
	"math"
)

func minCost(nums []int) int64 {
	flag := true
	for _, num := range nums {
		if num != nums[0] {
			flag = false
			break
		}
	}

	if flag {
		return 0
	}

	result, n, l := int64(math.MaxInt64), len(nums), 0
	for l < n {
		r := l
		for r+1 < n && nums[r+1] == nums[l] {
			r++
		}

		if r >= 1 && l <= n-2 {
			result = min(result, int64((n-(r-l+1))*nums[l]))
		}

		l = r + 1
	}

	return result
}
