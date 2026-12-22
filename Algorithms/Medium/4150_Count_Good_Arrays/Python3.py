class Solution:
    def countGoodArrays(self, nums: list[int]) -> int:
        m, mod = max(nums)+1, 10**9+7
        dp = [0] * m
        for i in range(1, nums[0]+1):
            dp[i] = 1

        for i in range(1, len(nums)):
            new_dp = [0] * m
            for j in range(1, nums[i]+1):
                new_dp[j] = (dp[j-1] + dp[j] + (dp[j+1] if j+1 < m else 0)) % mod
                
            dp = new_dp

        return sum(dp) % mod
