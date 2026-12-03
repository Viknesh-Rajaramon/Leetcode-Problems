class FenwickTree:
    def __init__(self, n: int):
        self.n = n
        self.tree = [0] * (n+2)
    
    def add(self, idx: int, val: int) -> None:
        while idx <= self.n:
            self.tree[idx] += val
            idx += idx & -idx
        
    def query(self, idx: int) -> int:
        res = 0
        while idx > 0:
            res += self.tree[idx]
            idx -= idx & -idx

        return res

class Solution:
    def rangeWeightedSum(self, nums: list[int], queries: list[list[int]]) -> list[int]:
        n = len(nums)
        tree, weighted_tree = FenwickTree(n), FenwickTree(n)
        for i in range(n):
            tree.add(i+1, nums[i])
            weighted_tree.add(i+1, (i+1) * nums[i])

        result = []
        for q in queries:
            if q[0] == 1:
                dx = q[2] - nums[q[1]]
                nums[q[1]] = q[2]
                tree.add(q[1]+1, dx)
                weighted_tree.add(q[1]+1, (q[1]+1) * dx)
            else:
                x = tree.query(q[2]+1) - tree.query(q[1])
                y = weighted_tree.query(q[2]+1) - weighted_tree.query(q[1])
                result.append(y - q[1] * x)

        return result
