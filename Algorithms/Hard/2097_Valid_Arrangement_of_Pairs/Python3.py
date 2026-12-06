from collections import defaultdict

class Solution:
    def validArrangement(self, pairs: list[list[int]]) -> list[list[int]]:
        adj, deg = defaultdict(list), defaultdict(int)
        for u, v in pairs:
            adj[v].append(u)
            deg[v] += 1
            deg[u] -= 1
        
        for v, d in deg.items():
            if d == 1:
                break
        
        result, stack, prev = [], [v], -1
        while stack:
            v = stack[-1]
            if adj[v]:
                stack.append(adj[v].pop())
            elif prev == -1:
                prev = stack.pop()
            else:
                curr = stack.pop()
                result.append((prev, curr))
                prev = curr
        
        return result
