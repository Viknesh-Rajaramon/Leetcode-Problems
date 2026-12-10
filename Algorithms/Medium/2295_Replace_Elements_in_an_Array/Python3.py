class Solution:
    def arrayChange(self, nums: list[int], operations: list[list[int]]) -> list[int]:
        trans = {}
        for x, y in reversed(operations):
            trans[x] = trans.get(y, y)
        
        for i, num in enumerate(nums):
            nums[i] = trans.get(num, num)
        
        return nums
