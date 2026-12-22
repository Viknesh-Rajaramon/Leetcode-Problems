class Solution {
public:
    int minDeletion(string s, int k) {
        unordered_map<char, int> freq;
        for (char c : s)
            ++freq[c];

        vector<int> counts;
        for (auto& [_, count] : freq)
            counts.push_back(count);

        sort(counts.begin(), counts.end());
        int result = 0;
        for (int i = 0; i < (int)counts.size()-k; ++i)
            result += counts[i];

        return result;
    }
};
