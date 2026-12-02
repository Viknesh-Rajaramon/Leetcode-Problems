from itertools import combinations

class Solution:
    def minSetBits(self, nums: list[int], k: int) -> int:
        n, BITS, sub = len(nums), 18, set()
        bit = [0] * BITS
        def bit_to_num() -> None:
            val = 0
            for i in range(BITS):
                if bit[i] == k:
                    val += 1 << i
            
            sub.add(val)

        def num_to_bit(num: int, flag: int) -> None:
            for i in range(BITS):
                if num & (1 << i):
                    bit[i] += flag

        for i in range(k):
            num_to_bit(nums[i], 1)
        
        bit_to_num()
        for i in range(k, n):
            num_to_bit(nums[i - k], -1)
            num_to_bit(nums[i], 1)
            bit_to_num()

        if 0 in sub:
            return -1

        arr = list(sub)
        def check(x: int):
            for comb in combinations(range(BITS), x):
                mask = 0
                for b in comb:
                    mask |= 1 << b
                
                if all((mask & val) != 0 for val in arr):
                    return True
            
            return False

        low, high = 1, BITS
        while low <= high:
            mid = (low+high) >> 1
            if check(mid):
                high = mid-1
            else:
                low = mid+1
        
        return low
