class Solution:
    def sortItems(self, n: int, m: int, group: list[int], beforeItems: list[list[int]]) -> list[int]:
        for i in range(n):
            if group[i] == -1:
                group[i] = m
                m += 1
        
        item_graph, group_graph = [[] for _ in range(n)], [[] for _ in range(m)]
        item_degree, group_degree = [0] * n, [0] * m
        for item, requirements in enumerate(beforeItems):
            for prev in requirements:
                if group[prev] == group[item]:
                    item_graph[prev].append(item)
                    item_degree[item] += 1
                else:
                    group_graph[group[prev]].append(group[item])
                    group_degree[group[item]] += 1
        
        def order(graph, degree):
            queue = [i for i, count in enumerate(degree) if count == 0]
            for node in queue:
                for other in graph[node]:
                    degree[other] -= 1
                    if degree[other] == 0:
                        queue.append(other)
            
            return queue if len(queue) == len(graph) else []
        
        groups = order(group_graph, group_degree)
        items = order(item_graph, item_degree)
        if not groups or not items:
            return []
        
        buckets = [[] for _ in range(m)]
        for item in items:
            buckets[group[item]].append(item)
        
        result = []
        for identifier in groups:
            for item in buckets[identifier]:
                result.append(item)

        return result
