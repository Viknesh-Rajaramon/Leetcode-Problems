from typing import List

class Solution:
    def longestSubarray(self, nums: List[int]) -> int:
        n = len(nums)
        if n <= 2:
            return n
        
        result, p = 2, -1 if nums[0] <= nums[1] else 0
        j = p+1
        for i in range(2, n):
            if nums[i-1] <= nums[i]:
                continue

            result = max(result, i-p)
            if (nums[i-2] <= nums[i] or (i+1 < n and nums[i-1] <= nums[i+1])):
                p = j
            else:
                p = i-1

            j = i

        if p < 0:
            return n

        result = max(result, n-p)
        return result
