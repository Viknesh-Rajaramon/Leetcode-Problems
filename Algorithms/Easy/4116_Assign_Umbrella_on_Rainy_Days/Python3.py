class Solution:
    def assignUmbrella(self, rain: list[int]) -> list[str]:
        result, n, count = [], len(rain), 0
        for i in range(n):
            if rain[i] == 0:
                result.append("None")
                continue
            
            if i+1 < n and rain[i+1] == 1 and count <= 0:
                result.append("Alice")
                count += 1
            else:
                result.append("Bob")
                count -= 1
        
        return result
