package main

func countPyramids(grid [][]int) int {
	result, m, n := 0, len(grid), len(grid[0])
	dp := make([][]int, m)
	for i := range m {
		dp[i] = make([]int, n)
	}

	for i := m - 1; i >= 0; i-- {
		for j := range n {
			if grid[i][j] == 0 {
				dp[i][j] = -1
			} else if i == m-1 || j == 0 || j == n-1 {
				dp[i][j] = 0
			} else {
				dp[i][j] = min(dp[i+1][j-1], dp[i+1][j], dp[i+1][j+1]) + 1
				result += dp[i][j]
			}
		}
	}

	for i := range m {
		for j := range n {
			if grid[i][j] == 0 {
				dp[i][j] = -1
			} else if i == 0 || j == 0 || j == n-1 {
				dp[i][j] = 0
			} else {
				dp[i][j] = min(dp[i-1][j-1], dp[i-1][j], dp[i-1][j+1]) + 1
				result += dp[i][j]
			}
		}
	}

	return result
}
