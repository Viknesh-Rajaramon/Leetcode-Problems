package main

import (
	"math"
	"slices"
)

func longestGoodSubsequence(nums []int) int {
	M := slices.Max(nums) - slices.Min(nums) + 1
	is_prime := make([]bool, M+1)
	for i := 2; i <= M; i++ {
		is_prime[i] = true
	}

	for i := 2; i <= int(math.Sqrt(float64(M))); i++ {
		if is_prime[i] {
			for j := i * i; j <= M; j += i {
				is_prime[j] = false
			}
		}
	}

	n := len(nums)
	dp := make([][]int, n+1)
	for i := range n + 1 {
		dp[i] = make([]int, n+1)
		for j := range n + 1 {
			dp[i][j] = -1
		}
	}

	abs := func(x int) int {
		if x < 0 {
			return -x
		}

		return x
	}

	var solve func(int, int) int
	solve = func(i, j int) int {
		if i == n {
			return 0
		}

		if dp[i][j] != -1 {
			return dp[i][j]
		}

		result := 0
		if j == n || is_prime[abs(nums[i]-nums[j])] {
			result = max(result, solve(i+1, i)+1)
		}

		result = max(result, solve(i+1, j))
		dp[i][j] = result
		return result
	}

	return solve(0, n)
}
