class Solution {
public:
    bool isPrefixString(string s, vector<string>& words) {
        int i = 0, j = 0;
        for (char c : s) {
            if (j == words[i].length()) {
                ++i;
                j = 0;
            }

            if (i >= words.size() || c != words[i][j])
                return false;
            
            ++j;
        }

        return j == words[i].length();
    }
};
