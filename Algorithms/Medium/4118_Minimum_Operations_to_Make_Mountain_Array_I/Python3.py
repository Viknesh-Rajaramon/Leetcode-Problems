from math import inf
from heapq import heappush,heappop

class Solution:
    def minOperations(self, nums: list[int]) -> int:
        n = len(nums)
        if n <= 2:
            return -1

        left_cost, left_req, max_heap, clamp, min_val = [0] * n, [0] * n, [], 0, 0
        for i in range(n-2):
            y = nums[i] - i
            if y < 1:
                clamp += 1 - y
                y = 1
            
            heappush(max_heap, -y)
            if -max_heap[0] > y:
                min_val += -max_heap[0] - y
                heappop(max_heap)
                heappush(max_heap, -y)

            left_cost[i+1] = clamp + min_val
            left_req[i+1] = -max_heap[0] + i+1

        result, max_heap, clamp, min_val = inf, [], 0, 0
        for j in range(n-2):
            i = n-1-j
            w = nums[i] - j
            if w < 1:
                clamp += 1 - w
                w = 1
            
            heappush(max_heap, -w)
            if -max_heap[0] > w:
                min_val += -max_heap[0] - w
                heappop(max_heap)
                heappush(max_heap, -w)

            right_cost = clamp + min_val
            right_req = -max_heap[0] + (j + 1)

            h = max(nums[i-1], left_req[i-1], right_req)
            result = min(result, left_cost[i-1] + right_cost + h - nums[i-1])

        return result
