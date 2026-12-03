class Solution:
    def countDominantElements(self, nums: list[int]) -> int:
        result, n = 0, len(nums)
        if n == 1:
            return 1
        
        if nums[0] >= nums[1]:
            result += 1
        
        for i in range(1, n-1):
            if 2*nums[i] >= nums[i-1] + nums[i+1]:
                result += 1

        if nums[n-1] >= nums[n-2]:
            result += 1
        
        return result
