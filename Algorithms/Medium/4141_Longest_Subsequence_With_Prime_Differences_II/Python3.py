class Solution:
    def longestGoodSubsequence(self, nums: list[int]) -> int:
        M = max(nums) - min(nums) + 1
        is_prime = [True] * (M+1)
        is_prime[0], is_prime[1] = False, False
        for i in range(2, int(M**0.5)+1):
            if is_prime[i]:
                for j in range(i*i, M+1, i):
                    is_prime[j] = False
        
        n = len(nums)
        dp = [[-1] * (n+1) for _ in range(n+1)]
        def solve(i: int, j: int) -> int:
            if i == n:
                return 0
            
            if dp[i][j] != -1:
                return dp[i][j]
            
            result = 0
            if j == n or is_prime[abs(nums[i] - nums[j])]:
                result = max(result, solve(i+1, i) + 1)
            
            result = max(result, solve(i+1, j))
            dp[i][j] = result
            return result

        return solve(0, n)
