class Solution:
    def appealSum(self, s: str) -> int:
        result, n, last = 0, len(s), [-1] * 26
        for i in range(n):
            c = ord(s[i]) - ord('a')
            result += (i-last[c]) * (n-i)
            last[c] = i
        
        return result
