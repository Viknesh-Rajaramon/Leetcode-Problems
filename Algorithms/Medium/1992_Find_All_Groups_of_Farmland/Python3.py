class Solution:
    def findFarmland(self, land: list[list[int]]) -> list[list[int]]:
        result, m, n = [], len(land), len(land[0])
        for r in range(m):
            for c in range(n):
                if land[r][c] == 0:
                    continue
                
                x, y = r, c
                while x < m and land[x][c] == 1:
                    y = c
                    while y < n and land[x][y] == 1:
                        land[x][y] = 0
                        y += 1

                    x += 1
                
                result.append([r, c, x-1, y-1])
        
        return result
