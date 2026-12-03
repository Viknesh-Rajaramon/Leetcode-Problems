from heapq import heapify, heappush, heappop

class Solution:
    def earliestActivationTimes(self, n: int, edges: list[list[int]], requiredSignals: list[int]) -> list[int]:
        graph = [[] for _ in range(n)]
        for u, v, d in edges:
            graph[u].append((v, d))
        
        result, signal_count, min_heap = [-1] * n, [0] * n, []
        result[0] = 0
        for v, d in graph[0]:
            min_heap.append((d, v))
        
        heapify(min_heap)
        while min_heap:
            t, u = heappop(min_heap)
            if result[u] != -1:
                continue
            
            signal_count[u] += 1
            if signal_count[u] < requiredSignals[u]:
                continue
            
            result[u] = t
            for v, d in graph[u]:
                heappush(min_heap, (t+d, v))

        return result
