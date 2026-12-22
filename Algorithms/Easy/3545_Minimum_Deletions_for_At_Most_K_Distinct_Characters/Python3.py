from collections import Counter

class Solution:
    def minDeletion(self, s: str, k: int) -> int:
        result, counts = 0, sorted(Counter(s).items(), key = lambda x: x[1])
        for i in range(len(counts)-k):
            result += counts[i][1]

        return result
