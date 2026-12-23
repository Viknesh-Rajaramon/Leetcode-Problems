class Solution {
public:
    long long appealSum(string s) {
        long long result = 0;
        int n = s.length();
        vector<int> last(26, -1);
        for (int i = 0; i < n; ++i) {
            int c = s[i] - 'a';
            result += 1LL * (i-last[c]) * (n-i);
            last[c] = i;
        }
        
        return result;
    }
};
