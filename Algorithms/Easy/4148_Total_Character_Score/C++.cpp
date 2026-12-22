class Solution {
public:
    int calculateScore(string word, string chars, vector<int>& limits) {
        int result = 0;
        unordered_map<char, int> freq;
        for (char c : word)
            ++freq[c];

        for (int i = 0; i < chars.length(); ++i)
            result += min(freq[chars[i]], limits[i]);

        return result;
    }
};
