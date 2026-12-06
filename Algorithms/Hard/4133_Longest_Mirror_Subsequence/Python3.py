class Solution:
    def longestMirrorSubsequence(self, nums: list[int]) -> int:
        n = len(nums)
        dp = [[[-1] * 2001 for _ in range(n)] for _ in range(n)]
        def solve(i: int, j: int, diff: int) -> int:
            if i > j:
                return 0 if diff == 0 else -1000000000
            
            if i == j:
                return 1 if diff == 0 else -1000000000
            
            if dp[i][j][diff+1000] != -1:
                return dp[i][j][diff+1000]
            
            skip_left = solve(i+1, j, diff)
            skip_right = solve(i, j-1, diff)
            pick = 2 + solve(i+1, j-1, diff + nums[i] - nums[j])
            dp[i][j][diff+1000] = max(pick, skip_left, skip_right)
            return dp[i][j][diff+1000]

        return solve(0, n-1, 0)
