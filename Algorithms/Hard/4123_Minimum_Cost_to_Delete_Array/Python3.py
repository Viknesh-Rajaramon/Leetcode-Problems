class Solution:
    def minCost(self, nums: list[int]) -> int:
        n = len(nums)
        result = nums[0] + nums[n-1]
        if n == 2:
            return result
        
        arr = nums[1 : n-1]
        arr.sort()
        curr = result
        for i in range(0, n-3, 2):
            curr += arr[i] + arr[i+1]
            result = min(result, curr)

        return result
