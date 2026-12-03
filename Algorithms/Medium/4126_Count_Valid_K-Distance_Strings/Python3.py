class Solution:
    def countValidStrings(self, n: int, k: int) -> int:
        def mod_pow(base: int, power: int, mod: int) -> int:
            if mod == 1:
                return 0
            
            result, base = 1, base % mod
            while power > 0:
                if power%2 == 1:
                    result = (result*base) % mod
                
                base = base * base % mod
                power >>= 1
                
            return result
        
        mod = 10**9+7
        return mod_pow(26, k, mod) * mod_pow(25, n-k, mod) % mod
