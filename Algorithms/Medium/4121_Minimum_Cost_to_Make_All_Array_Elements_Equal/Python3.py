from math import inf

class Solution:
    def minCost(self, nums: list[int]) -> int:
        flag = True
        for num in nums:
            if num != nums[0]:
                flag = False
                break

        if flag:
            return 0
        
        result, n, l = inf, len(nums), 0
        while l < n:
            r = l
            while r+1 < n and nums[r+1] == nums[l]:
                r += 1
            
            if r >= 1 and l <= n-2:
                result = min(result, (n - (r - l + 1)) * nums[l])
            
            l = r+1
        
        return result
