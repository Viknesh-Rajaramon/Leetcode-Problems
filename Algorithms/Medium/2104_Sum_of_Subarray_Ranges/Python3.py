class Solution:
    def subArrayRanges(self, nums: list[int]) -> int:
        result, n, stack = 0, len(nums), []
        for r in range(n+1):
            while stack and (r == n or nums[stack[-1]] >= nums[r]):
                mid = stack.pop()
                l = stack[-1] if stack else -1
                result -= nums[mid] * (mid-l) * (r-mid)

            stack.append(r)

        stack.clear()
        for r in range(n+1):
            while stack and (r == n or nums[stack[-1]] <= nums[r]):
                mid = stack.pop()
                l = stack[-1] if stack else -1
                result += nums[mid] * (mid-l) * (r-mid)

            stack.append(r)

        return result
