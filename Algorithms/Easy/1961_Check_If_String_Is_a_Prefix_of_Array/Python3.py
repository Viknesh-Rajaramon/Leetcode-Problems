class Solution:
    def isPrefixString(self, s: str, words: list[str]) -> bool:
        i, j = 0, 0
        for c in s:
            if j == len(words[i]):
                i += 1
                j = 0

            if i >= len(words) or c != words[i][j]:
                return False
            
            j += 1

        return j == len(words[i])
