from typing import List

class Solution:
    def maxProduct(self, nums: List[int]) -> int:
        mx_1, mx_2 = 0, 0
        for num in nums:
            num = abs(num)
            if num > mx_1:
                mx_2, mx_1 = mx_1, num
            elif num > mx_2:
                mx_2 = num
        
        return mx_1 * mx_2 * 100000
