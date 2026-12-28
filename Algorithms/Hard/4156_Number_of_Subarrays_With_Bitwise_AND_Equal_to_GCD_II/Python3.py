from math import gcd

class FenwickTree:
    def __init__(self, n: int):
        self.n = n
        self.delta = [0] * (n+1)
        self.weighted = [0] * (n+1)
    
    def add(self, low: int, high: int) -> None:
        i = low+1
        while i <= self.n:
            self.delta[i] += 1
            self.weighted[i] += low
            i += i & -i

        i = high+1
        while i <= self.n:
            self.delta[i] -= 1
            self.weighted[i] -= high
            i += i & -i
    
    def query(self, idx: int) -> int:
        res, i = 0, idx
        while i > 0:
            res += idx * self.delta[i] - self.weighted[i]
            i -= i & -i
        
        return res

class Solution:
    def countSubarrays(self, nums: list[int], queries: list[list[int]]) -> list[int]:
        n = len(nums)
        by_right, limit = [[] for _ in range(n)], 0
        for i, (l, r) in enumerate(queries):
            by_right[r].append((l, i))
            limit = max(limit, l)

        ft = FenwickTree(limit)
        result, runs, total, prev = [0] * len(queries), [], 0, 0
        for r, num in enumerate(nums):
            if num != prev:
                new_runs, a, g, low = [], num, num, r
                for old_a, old_g, old_low in runs:
                    next_a = old_a & num
                    if next_a == 0:
                        break
                    
                    next_g = gcd(old_g, num)
                    if next_a != a or next_g != g:
                        new_runs.append((a, g, low))
                        a, g = next_a, next_g
                    
                    low = old_low
                
                new_runs.append((a, g, low))
                runs, prev = new_runs, num

            high, block_end = r, -1
            for a, g, low in runs:
                if a == g:
                    if block_end == -1:
                        block_end = high
                elif block_end != -1:
                    if high < block_end:
                        total += block_end - high
                        ft.add(high, block_end)
                    
                    block_end = -1
                
                high = low

            if block_end > high:
                total += block_end - high
                ft.add(high, block_end)

            for l, i in by_right[r]:
                result[i] = total+r-l+1-ft.query(l)

        return result
