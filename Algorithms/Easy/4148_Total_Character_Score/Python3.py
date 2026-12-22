from collections import Counter

class Solution:
    def calculateScore(self, word: str, chars: str, limits: list[int]) -> int:
        result, freq = 0, Counter(word)
        for i in range(len(chars)):
            result += min(freq[chars[i]], limits[i])

        return result
