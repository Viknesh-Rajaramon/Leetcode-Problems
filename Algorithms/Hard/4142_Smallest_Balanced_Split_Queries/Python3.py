class Solution:
    def balancedSplits(self, s: str, queries: list[str]) -> list[int]:
        n, first, last = len(s), [-1] * 26, [-1] * 26
        for i, c in enumerate(s):
            m = ord(c) - 97
            if first[m] == -1:
                first[m] = i
            
            last[m] = i
        
        def diff(start: int, end: int, mid: int) -> int:
            res = 0
            for c in range(start, end+1):
                if first[c] == -1:
                    continue
                
                res += (1 if first[c] <= mid else 0) - (1 if last[c] > mid else 0)

            return res
        
        result, dp = [], [[-2] * 26 for _ in range(26)]
        for q in queries:
            i, j = ord(q[0]) - 97, ord(q[1]) - 97
            if dp[i][j] == -2:
                low, high = 0, n-2
                while low < high:
                    mid = (low+high) >> 1
                    if diff(i, j, mid) >= 0:
                        high = mid
                    else:
                        low = mid+1
                
                dp[i][j] = low if diff(i, j, low) == 0 else -1
            
            result.append(dp[i][j])

        return result
