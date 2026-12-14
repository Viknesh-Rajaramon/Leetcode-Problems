class Solution:
    def countPyramids(self, grid: list[list[int]]) -> int:
        result, m, n = 0, len(grid), len(grid[0])
        dp = [[0] * n for _ in range(m)]
        for i in range(m-1, -1, -1):
            for j in range(n):
                if grid[i][j] == 0:
                    dp[i][j] = -1
                elif i == m-1 or j == 0 or j == n-1:
                    dp[i][j] = 0
                else:
                    dp[i][j] = min(dp[i+1][j-1], dp[i+1][j], dp[i+1][j+1]) + 1
                    result += dp[i][j]
        
        for i in range(m):
            for j in range(n):
                if grid[i][j] == 0:
                    dp[i][j] = -1
                elif i == 0 or j == 0 or j == n-1:
                    dp[i][j] = 0
                else:
                    dp[i][j] = min(dp[i-1][j-1], dp[i-1][j], dp[i-1][j+1]) + 1
                    result += dp[i][j]
        
        return result
