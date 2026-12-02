class Solution:
    def countConsistent(self, nums: list[int]) -> int:
        n = len(nums)
        l, r, stack = [-1] * n, [n] * n, []
        for i in range(n):
            while stack and (nums[stack[-1]] & nums[i]) == nums[i] and nums[stack[-1]] != nums[i]:
                stack.pop()
            
            if stack:
                l[i] = stack[-1]
            
            stack.append(i)
        
        result, stack = 0, []
        for i in range(n-1, -1, -1):
            while stack and (nums[stack[-1]] & nums[i]) == nums[i]:
                stack.pop()
            
            if stack:
                r[i] = stack[-1]
            
            result += (r[i] - i) * (i - l[i])
            stack.append(i)
        
        return result
