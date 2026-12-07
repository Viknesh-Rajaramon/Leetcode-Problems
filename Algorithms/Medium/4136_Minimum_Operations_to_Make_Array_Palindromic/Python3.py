from collections import defaultdict

class Solution:
    def minOperations(self, nums: list[int]) -> int:
        n, graph = len(nums), defaultdict(list)
        for i in range(n//2):
            x, y = nums[i], nums[n-1-i]
            if x != y:
                graph[x].append(y)
                graph[y].append(x)

        result, visited = 0, set()
        for x in graph:
            if x in visited:
                continue

            visited.add(x)
            stack, size = [x], 0
            while stack:
                u = stack.pop()
                size += 1
                for v in graph[u]:
                    if v not in visited:
                        visited.add(v)
                        stack.append(v)

            result += size-1

        return result
