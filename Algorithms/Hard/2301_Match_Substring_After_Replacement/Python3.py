class Solution:
    def matchReplacement(self, s: str, sub: str, mappings: list[list[str]]) -> bool:
        def idx(c: str) -> int:
            if '0' <= c <= '9':
                return ord(c) - ord('0')
            
            if 'A' <= c <= 'Z':
                return ord(c) - ord('A') + 10
            
            return ord(c) - ord('a') + 36
        
        m, n, allowed = len(s), len(sub), [1 << i for i in range(62)]
        for a, b in mappings:
            allowed[idx(a)] |= 1 << idx(b)
        
        for i in range(m-n+1):
            for j in range(n):
                if not (allowed[idx(sub[j])] & (1 << idx(s[i+j]))):
                    break
                
                if j == n-1:
                    return True
        
        return False
