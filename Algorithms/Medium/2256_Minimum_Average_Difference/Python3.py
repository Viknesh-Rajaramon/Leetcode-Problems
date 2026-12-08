from math import inf

class Solution:
    def minimumAverageDifference(self, nums: list[int]) -> int:
        result, min_val, n, first, last = 0, inf, len(nums), 0, sum(nums)
        for i in range(n):
            first += nums[i]
            last -= nums[i]
            min_avg = abs((first//(i+1)) - (last//(n-i-1))) if i != n-1 else abs(first//(i+1))
            if min_avg < min_val:
                result, min_val = i, min_avg

        return result
