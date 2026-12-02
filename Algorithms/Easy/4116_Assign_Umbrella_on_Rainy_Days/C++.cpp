class Solution {
public:
    vector<string> assignUmbrella(vector<int>& rain) {
        vector<string> result;
        int n = rain.size(), count = 0;
        for (int i = 0; i < n; ++i) {
            if (rain[i] == 0) {
                result.push_back("None");
                continue;
            }

            if (i+1 < n && rain[i+1] == 1 && count <= 0) {
                result.push_back("Alice");
                ++count;
            } else {
                result.push_back("Bob");
                --count;
            }
        }
        
        return result;
    }
};
