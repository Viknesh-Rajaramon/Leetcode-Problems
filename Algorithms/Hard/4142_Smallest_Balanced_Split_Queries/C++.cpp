class Solution {
public:
    vector<int> balancedSplits(string s, vector<string>& queries) {
        int n = s.length();
        vector<int> first(26, -1), last(26, -1);
        for (int i = 0; i < n; ++i) {
            int m = int(s[i] - 'a');
            if (first[m] == -1)
                first[m] = i;
            
            last[m] = i;
        }
        
        function<int(int, int, int)> diff = [&](int start, int end, int mid) {
            int res = 0;
            for (int c = start; c <= end; ++c) {
                if (first[c] == -1)
                    continue;
                
                res += (first[c] <= mid ? 1 : 0) - (last[c] > mid ? 1 : 0);
            }

            return res;
        };
        
        vector<int> result;
        vector<vector<int>> dp(26, vector<int>(26, -2));
        for (string q : queries) {
            int i = int(q[0] - 'a'), j = int(q[1] - 'a');
            if (dp[i][j] == -2) {
                int low = 0, high = n-2;
                while (low < high) {
                    int mid = (low+high) >> 1;
                    if (diff(i, j, mid) >= 0)
                        high = mid;
                    else
                        low = mid+1;
                }
                
                dp[i][j] = diff(i, j, low) == 0 ? low : -1;
            }
            
            result.push_back(dp[i][j]);
        }

        return result;
    }
};
