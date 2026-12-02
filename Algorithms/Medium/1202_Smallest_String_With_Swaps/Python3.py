from collections import defaultdict

class UF:
    def __init__(self, n: int):
        self.parent = list(range(n))
        self.size = [0] * n
    
    def find(self, x: int):
        if self.parent[x] != x:
            self.parent[x] = self.find(self.parent[x])
        
        return self.parent[x]
    
    def union(self, x: int, y: int) -> None:
        x, y = self.find(x), self.find(y)
        if x == y:
            return
        
        if self.size[x] < self.size[y]:
            x, y = y, x
        
        self.parent[y] = x
        if self.size[x] == self.size[y]:
            self.size[x] += 1

class Solution:
    def smallestStringWithSwaps(self, s: str, pairs: list[list[int]]) -> str:
        n = len(s)
        uf = UF(n)
        for a, b in pairs:
            uf.union(a, b)
        
        root, letters = list(map(uf.find, range(n))), defaultdict(list)
        for r, c in zip(root, s):
            letters[r].append(c)
        
        for chars in letters.values():
            chars.sort(reverse = True)

        return "".join(letters[r].pop() for r in root)
