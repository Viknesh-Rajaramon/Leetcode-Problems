package main

import (
	"math"
)

func minimumAverageDifference(nums []int) int {
	abs := func(x int) int {
		if x < 0 {
			return -x
		}

		return x
	}

	result, min_val, n, first, last := 0, math.MaxInt, len(nums), 0, 0
	for i := range n {
		last += nums[i]
	}

	for i := range n {
		first += nums[i]
		last -= nums[i]
		min_avg := 0
		if i != n-1 {
			min_avg = abs((first / (i + 1)) - (last / (n - i - 1)))
		} else {
			min_avg = abs(first / (i + 1))
		}

		if min_avg < min_val {
			result, min_val = i, min_avg
		}
	}

	return result
}
