class Solution:
    def extremumRatioSum(self, nums: list[int]) -> int:
        result, count, prev = 0, 0, nums[0]
        for num in nums:
            if prev == num:
                count += 1
            else:
                count, prev = 1, num
            
            result += count

        return result
