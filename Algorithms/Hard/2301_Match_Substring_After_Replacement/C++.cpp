class Solution {
public:
    bool matchReplacement(string s, string sub, vector<vector<char>>& mappings) {
        function<int(char)> idx = [&](char c) {
            if ('0' <= c && c <= '9')
                return c - '0';

            if ('A' <= c && c <= 'Z')
                return c - 'A' + 10;

            return c - 'a' + 36;
        };

        int m = s.length(), n = sub.length();
        vector<long long> allowed(62);
        for (int i = 0; i < 62; ++i)
            allowed[i] = (long long)1 << i;

        for (vector<char>& p : mappings)
            allowed[idx(p[0])] |= (long long)1 << idx(p[1]);

        for (int i = 0; i <= m-n; ++i) {
            for (int j = 0; j < n; ++j) {
                if ((allowed[idx(sub[j])] & ((long long)1 << idx(s[i+j]))) == 0)
                    break;

                if (j == n-1)
                    return true;
            }
        }

        return false;
    }
};
