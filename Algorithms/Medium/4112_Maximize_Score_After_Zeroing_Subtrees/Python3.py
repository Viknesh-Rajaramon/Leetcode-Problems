from math import inf

class Solution:
    def maxScore(self, parent: list[int], op: list[int], score: list[int]) -> int:
        n = len(parent)
        tree = [[] for _ in range(n)]
        for i in range(1, n):
            tree[i].append(parent[i])
            tree[parent[i]].append(i)
        
        def dfs(node: int, parent: int) -> int:
            result, min_score = score[node], inf
            for child in tree[node]:
                if child == parent:
                    continue
                
                subtree_score = dfs(child, node)
                result += subtree_score
                min_score = min(min_score, subtree_score)
            
            if min_score != inf and (op[node] == 1 or min_score < 0):
                result -= min_score
            
            return result

        return dfs(0, -1)
