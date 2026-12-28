class Solution {
public:
    long long findPermutationDifference(string s, string t) {
        vector<vector<int>> pos(26);
        vector<int> idx(26);
        for (int i = 0; i < s.length(); ++i)
            pos[int(s[i] - 'a')].push_back(i);

        long long result = 0;
        for (int i = 0; i < t.length(); ++i) {
            int j = t[i] - 'a';
            result += abs(pos[j][idx[j]] - i);
            ++idx[j];
        }

        return result;
    }
};
