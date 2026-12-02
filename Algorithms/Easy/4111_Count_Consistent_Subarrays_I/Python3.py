class Solution:
    def countConsistent(self, nums: list[int]) -> int:
        result, n = 0, len(nums)
        for i in range(n):
            min_, curr = nums[i], nums[i]
            for j in range(i, n):
                curr &= nums[j]
                min_ = min(min_, nums[j])
                if curr == min_:
                    result += 1

        return result
