class Solution {
public:
    string resultingString(string s) {
        string stack;
        for (char c : s) {
            if (stack.empty()) {
                stack.push_back(c);
                continue;
            }

            int diff = abs(stack.back() - c);
            if (!stack.empty() && (diff == 1 || diff == 25))
                stack.pop_back();
            else
                stack.push_back(c);
        }   
        
        return stack;
    }
};
