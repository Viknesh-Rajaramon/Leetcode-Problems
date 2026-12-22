class UF:
    def __init__(self, n: int):
        self.parent = list(range(n+2))
        self.block_left = list(range(n+2))
        self.block_right = list(range(n+2))
        self.is_less = [False] * (n+2)
    
    def find(self, x: int) -> int:
        if self.parent[x] != x:
            self.parent[x] = self.find(self.parent[x])
        
        return self.parent[x]
    
    def union(self, x: int, y: int) -> None:
        x, y = self.find(x), self.find(y)
        if x != y:
            self.parent[y] = x
            self.block_left[x] = min(self.block_left[x], self.block_left[y])
            self.block_right[x] = max(self.block_right[x], self.block_right[y])

class Solution:
    def extremumRatioSum(self, nums: list[int]) -> int:
        n, m = len(nums), max(nums)
        pos = [0] * (m+1)
        for idx, num in enumerate(nums):
            pos[num] = idx+1
            
        left_min, right_min, stack = [1] * (n+1), [n] * (n+1), []
        for i in range(1, n+1):
            while stack and nums[stack[-1] - 1] > nums[i-1]:
                right_min[stack.pop()] = i-1
            
            if stack:
                left_min[i] = stack[-1]+1
            
            stack.append(i)
            
        queries_at_T = [[] for _ in range(m+1)]
        for i in range(1, n+1):
            for T in range(nums[i-1], m+1, nums[i-1]):
                queries_at_T[T].append(i)

        result, uf = 0, UF(n)
        for T in range(1, m+1):
            if T > 1 and pos[T-1] > 0:
                idx = pos[T-1]
                uf.is_less[idx] = True
                if uf.is_less[idx-1]:
                    uf.union(idx-1, idx)
                
                if uf.is_less[idx+1]:
                    uf.union(idx, idx+1)
                
            for i in queries_at_T[T]:
                result += (i-left_min[i]+1) * (right_min[i]-i+1)
                if uf.is_less[i]:
                    root = uf.find(i)
                    prev_ge = max(uf.block_left[root]-1, left_min[i]-1)
                    next_ge = min(uf.block_right[root]+1, right_min[i]+1)
                    result -= (i - prev_ge) * (next_ge - i)
                    
        return result
