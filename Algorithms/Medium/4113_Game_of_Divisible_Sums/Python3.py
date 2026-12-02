class Solution:
    def maxDifference(self, nums: list[int]) -> int:
        result, dp = nums[-1], 0
        for i in range(len(nums)-2, -1, -1):
            one = nums[i] + (result if nums[i]%3 != 0 else -result)
            two = nums[i] + nums[i+1] + (dp if (nums[i] + nums[i+1]) % 3 != 0 else -dp)            
            dp = result
            result = max(one, two)

        return result
