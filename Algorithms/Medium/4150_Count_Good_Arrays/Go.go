package main

import (
	"slices"
)

func countGoodArrays(nums []int) int {
	m, mod := slices.Max(nums)+1, int(1e9+7)
	dp := make([]int, m)
	for i := 1; i <= nums[0]; i++ {
		dp[i] = 1
	}

	for i := 1; i < len(nums); i++ {
		new_dp := make([]int, m)
		for j := 1; j <= nums[i]; j++ {
			if j+1 < m {
				new_dp[j] = (dp[j-1] + dp[j] + dp[j+1]) % mod
			} else {
				new_dp[j] = (dp[j-1] + dp[j]) % mod
			}
		}

		dp = new_dp
	}

	result := 0
	for _, val := range dp {
		result = (result + val) % mod
	}

	return result
}
