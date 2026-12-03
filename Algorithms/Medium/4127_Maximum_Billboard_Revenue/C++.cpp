class Solution {
public:
    long long maxRevenue(vector<int>& positions, vector<int>& revenue, int gap, int boost) {
        int n = positions.size(), l = 0;
        vector<long long> prefix(n+1), suffix(n+1);
        for (int i = 0; i < n; ++i) {
            while (l < i && positions[i] - positions[l] >= gap)
                ++l;
            
            prefix[i+1] = max(prefix[i], prefix[l] + revenue[i]);
        }
        
        int r = n-1;
        for (int i = n-1; i >= 0; --i) {
            while (r > i && positions[r] - positions[i] >= gap)
                --r;
            
            suffix[i] = max(suffix[i+1], suffix[r+1] + revenue[i]);
        }
        
        long long result = prefix[n];
        l = 0;
        r = 0;
        for (int i = 0; i < n; ++i) {
            while (l < i && positions[i] - positions[l] >= 2*gap)
                ++l;
            
            r = max(r, i+1);
            while (r < n && positions[r] - positions[i] < 2*gap)
                ++r;
            
            result = max(result, prefix[l] + suffix[r] + 1LL * revenue[i] * boost);
        }

        return result;
    }
};
