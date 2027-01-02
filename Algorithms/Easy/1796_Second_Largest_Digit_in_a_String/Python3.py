class Solution:
    def secondHighest(self, s: str) -> int:
        first, second = -1, -1
        for c in s:
            if c < '0' or c > '9':
                continue
            
            num = int(c)
            if num > first:
                second, first = first, num
            elif second < num < first:
                second = num

        return second
