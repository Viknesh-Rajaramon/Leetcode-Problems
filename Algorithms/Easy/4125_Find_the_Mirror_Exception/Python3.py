class Solution:
    def findMirrorException(self, nums: list[int]) -> int:
        def reverse_num(x: int) -> int:
            num = 0
            while x > 0:
                num = num*10 + x%10
                x //= 10
            
            return num
        
        s = set(nums)
        for num in s:
            if reverse_num(num) not in s:
                return num

        return -1
