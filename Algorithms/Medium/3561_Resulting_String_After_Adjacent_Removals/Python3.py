class Solution:
    def resultingString(self, s: str) -> str:
        stack = []
        for c in s:
            if not stack:
                stack.append(c)
                continue

            diff = abs(ord(stack[-1]) - ord(c))
            if stack and diff == 1 or diff == 25:
                stack.pop()
            else:
                stack.append(c)
        
        return "".join(stack)
