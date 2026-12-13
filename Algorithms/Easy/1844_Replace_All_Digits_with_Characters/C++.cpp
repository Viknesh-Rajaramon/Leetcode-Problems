class Solution {
public:
    string replaceDigits(string s) {
        string result = "";
        int n = s.length();
        for (int i = 0; i < n; i += 2) {
            result += s[i];
            if (i+1 < n)
                result += s[i] + s[i+1] - '0';
        }
        
        return result;
    }
};
