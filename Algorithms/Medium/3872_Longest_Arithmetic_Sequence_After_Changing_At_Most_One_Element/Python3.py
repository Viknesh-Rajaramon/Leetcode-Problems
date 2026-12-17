from typing import List

class Solution:
    def longestArithmetic(self, nums: List[int]) -> int:
        result, n, l, r, prev = 3, len(nums), 0, 2, nums[1]
        d = prev - nums[0]
        while r < n:
            curr = nums[r]
            d2 = curr - prev
            if d2 == d:
                prev = curr
                r += 1
                continue

            two_d = d << 1
            if r+1 < n and (nums[r+1] - prev) == two_d:
                i = r+2
                i_prev = nums[r+1]
                while i < n and nums[i] - i_prev == d:
                    i_prev = nums[i]
                    i += 1
                
                result = max(result, i-l)
                if i > r+2:
                    l, r, prev = r+1, i, i_prev
                    if n-l+2 <= result:
                        return result
                    
                    continue
            elif l > 1 and (nums[l] - nums[l-2]) == two_d:
                result = max(result, r-l+2)
            else:
                result = max(result, r-l+1)

            d, l, prev = d2, r-1, curr
            if n-l+2 <= result:
                return result
            
            r += 1

        if l > 1 and (nums[l] - nums[l-2]) == (d << 1):
            result = max(result, n-l+2)
        else:
            result = max(result, n-l + (1 if l > 0 else 0))

        return result
