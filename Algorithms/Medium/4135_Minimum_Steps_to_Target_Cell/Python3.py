from heapq import heapify, heappush, heappop

class Solution:
    def minStepsToTarget(self, grid: list[list[int]], target: list[int]) -> int:
        m, n = len(grid), len(grid[0])
        dirs = [(-1, 0), (0, 1), (1, 0), (0, -1)]
        min_heap = [(0, target[0], target[1])]
        heapify(min_heap)
        while min_heap:
            d, r, c = heappop(min_heap)
            if r < 0 or r >= m or c < 0 or c >= n:
                return d
            
            for i, (dr, dc) in enumerate(dirs):
                if ((grid[r][c] >> i) & 1) == 0:
                    continue
                
                nr, nc = r+dr, c+dc
                heappush(min_heap, (d+1, nr, nc))
            
            grid[r][c] = 0
        
        return -1
