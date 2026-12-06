class Solution {
public:
    int longestMirrorSubsequence(vector<int>& nums) {
        int n = nums.size();
        vector<vector<vector<int>>> dp(n, vector<vector<int>>(n, vector<int>(2001, -1)));
        function<int(int, int, int)> solve = [&](int i, int j, int diff) {
            if (i > j)
                return (diff == 0) ? 0 : -1000000000;
            
            if (i == j)
                return (diff == 0) ? 1 : -1000000000;
            
            if (dp[i][j][diff+1000] != -1)
                return dp[i][j][diff+1000];
            
            int skip_left = solve(i+1, j, diff);
            int skip_right = solve(i, j-1, diff);
            int pick = 2 + solve(i+1, j-1, diff + nums[i] - nums[j]);
            dp[i][j][diff+1000] = max({pick, skip_left, skip_right});
            return dp[i][j][diff+1000];
        };

        return solve(0, n-1, 0);
    }
};
