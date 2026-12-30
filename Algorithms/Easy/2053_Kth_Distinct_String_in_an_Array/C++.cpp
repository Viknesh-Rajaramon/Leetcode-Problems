class Solution {
public:
    string kthDistinct(vector<string>& arr, int k) {
        unordered_map<string, int> counts;
        for (string word : arr)
            ++counts[word];
        
        for (string word : arr) {
            if (counts[word] == 1) {
                --k;
                if (k == 0)
                    return word;
            }
        }
        
        return "";
    }
};
