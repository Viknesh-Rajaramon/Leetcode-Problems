class Solution:
    def findPermutationDifference(self, s: str, t: str) -> int:
        pos, idx = [[] for _ in range(26)], [0] * 26
        for i in range(len(s)):
            pos[ord(s[i]) - 97].append(i)

        result = 0
        for i in range(len(t)):
            j = ord(t[i]) - 97
            result += abs(pos[j][idx[j]] - i)
            idx[j] += 1

        return result
