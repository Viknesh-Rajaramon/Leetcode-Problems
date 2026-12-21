class Solution:
    def extremumRatioSum(self, nums: list[int]) -> float:
        result, n = 0.0, len(nums)
        for i in range(n):
            maxi, mini = nums[i], nums[i]
            for j in range(i, n):
                mini = min(mini, nums[j])
                maxi = max(maxi, nums[j])
                result += maxi / mini
        
        return result
