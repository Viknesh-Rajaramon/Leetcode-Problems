from math import inf
from heapq import heappop, heappush

class Solution:
    def sortArray(self, nums: list[int], pre: list[int], cost: list[int]) -> int:
        start, target = tuple(nums), tuple(range(len(nums)))
        if start == target:
            return 0

        operations = [(length, price) for length, price in zip(pre, cost) if length > 1]
        distances, heap = {start: 0}, [(0, start)]
        while heap:
            current_cost, state = heappop(heap)
            if state == target:
                return current_cost

            if current_cost > distances[state]:
                continue

            for length, price in operations:
                next_state = state[ : length][ : : -1] + state[length : ]
                next_cost = current_cost + price
                if next_cost < distances.get(next_state, inf):
                    distances[next_state] = next_cost
                    heappush(heap, (next_cost, next_state))

        return -1
