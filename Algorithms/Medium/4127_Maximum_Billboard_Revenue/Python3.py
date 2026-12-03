class Solution:
    def maxRevenue(self, positions: list[int], revenue: list[int], gap: int, boost: int) -> int:
        n = len(positions)
        prefix, suffix, l = [0] * (n+1), [0] * (n+1), 0
        for i in range(n):
            while l < i and positions[i] - positions[l] >= gap:
                l += 1
            
            prefix[i+1] = max(prefix[i], revenue[i] + prefix[l])
        
        r = n-1
        for i in range(n-1, -1, -1):
            while r > i and positions[r] - positions[i] >= gap:
                r -= 1
            
            suffix[i] = max(suffix[i+1], revenue[i] + suffix[r+1])
        
        result, l, r = prefix[n], 0, 0
        for i in range(n):
            while l < i and positions[i] - positions[l] >= 2*gap:
                l += 1
            
            r = max(r, i+1)
            while r < n and positions[r] - positions[i] < 2*gap:
                r += 1
            
            result = max(result, revenue[i] * boost + prefix[l] + suffix[r])

        return result
