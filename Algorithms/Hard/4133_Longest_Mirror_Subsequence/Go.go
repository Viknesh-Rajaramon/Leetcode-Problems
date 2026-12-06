package main

func longestMirrorSubsequence(nums []int) int {
	n := len(nums)
	dp := make([][][]int, n)
	for i := range n {
		dp[i] = make([][]int, n)
		for j := range n {
			dp[i][j] = make([]int, 2001)
			for k := range 2001 {
				dp[i][j][k] = -1
			}
		}
	}

	var solve func(int, int, int) int
	solve = func(i, j, diff int) int {
		if i > j {
			if diff == 0 {
				return 0
			}

			return -1000000000
		}

		if i == j {
			if diff == 0 {
				return 1
			}

			return -1000000000
		}

		if dp[i][j][diff+1000] != -1 {
			return dp[i][j][diff+1000]
		}

		skip_left := solve(i+1, j, diff)
		skip_right := solve(i, j-1, diff)
		pick := 2 + solve(i+1, j-1, diff+nums[i]-nums[j])
		dp[i][j][diff+1000] = max(pick, skip_left, skip_right)
		return dp[i][j][diff+1000]
	}

	return solve(0, n-1, 0)
}
