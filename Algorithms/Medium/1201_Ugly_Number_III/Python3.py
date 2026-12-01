from math import gcd

class Solution:
    def nthUglyNumber(self, n: int, a: int, b: int, c: int) -> int:
        ab, ac, bc = a // gcd(a, b) * b, a // gcd(a, c) * c, b // gcd(b, c) * c
        abc = ab // gcd(ab, c) * c
        low, high = 1, 2 * 10**9
        while low < high:
            mid = (low+high) >> 1
            count = mid // a + mid // b + mid // c - mid // ab - mid // ac - mid // bc + mid // abc
            if count >= n:
                high = mid
            else:
                low = mid+1
        
        return low
