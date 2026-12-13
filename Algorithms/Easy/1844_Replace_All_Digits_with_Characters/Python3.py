class Solution:
    def replaceDigits(self, s: str) -> str:
        result, n = [], len(s)
        for i in range(0, n, 2):
            result.append(s[i])
            if i+1 < n:
                result.append(chr(ord(s[i]) + int(s[i+1])))
        
        return "".join(result)
