from collections import defaultdict

class Solution:
    def countPairs(self, nums: list[int], d: int) -> int:
        def digit_sum(x: int) -> int:
            res = 0
            while x > 0:
                res += x%10
                x //= 10

            return res

        result, sum_of_digits = 0, defaultdict(int)
        for i in range(d, len(nums)):
            sum_of_digits[digit_sum(nums[i-d])] += 1
            result += sum_of_digits[digit_sum(nums[i])]
        
        return result
