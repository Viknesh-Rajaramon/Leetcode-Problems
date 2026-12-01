class UF:
    def __init__(self, n: int):
        self.parent = list(range(n))
        self.size = [1] * n
        self.n = n
        self.count = n
    
    def find(self, x: int) -> int:
        if self.parent[x] != x:
            self.parent[x] = self.find(self.parent[x])
        
        return self.parent[x]
    
    def union(self, x: int, y: int) -> bool:
        x, y = self.find(x), self.find(y)
        if x == y:
            return False
        
        if self.size[x] < self.size[y]:
            x, y = y, x
        
        self.parent[y] = x
        self.size[x] += self.size[y]
        self.count -= 1
        return True

class Solution:
    def friendRequests(self, n: int, restrictions: list[list[int]], requests: list[list[int]]) -> list[bool]:
        result, uf = [], UF(n)
        for req in requests:
            x, y = uf.find(req[0]), uf.find(req[1])
            if x == y:
                result.append(True)
                continue

            check = True
            for res in restrictions:
                u, v = uf.find(res[0]), uf.find(res[1])
                if (x == u and y == v) or (x == v and y == u):
                    check = False
                    break
            
            if check:
                result.append(True)
                uf.union(x, y)
            else:
                result.append(False)

        return result
