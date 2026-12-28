from math import gcd

class Solution:
    def countSubarrays(self, nums: list[int]) -> int:
        result, dp = 0, []
        for num in nums:
            new_dp = [(num, num, 1)]
            for old_gcd, old_and, old_freq in dp:
                new_gcd, new_and = gcd(old_gcd, num), old_and & num
                if new_dp[-1][0] == new_gcd and new_dp[-1][1] == new_and:
                    new_dp[-1] = (new_gcd, new_and, new_dp[-1][-1] + old_freq)
                else:
                    new_dp.append((new_gcd, new_and, old_freq))

            for g, a, f in new_dp:
                if g == a:
                    result += f

            dp = new_dp

        return result
