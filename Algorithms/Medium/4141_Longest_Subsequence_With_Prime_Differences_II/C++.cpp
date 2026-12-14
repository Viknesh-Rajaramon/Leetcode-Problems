class Solution {
public:
    int longestGoodSubsequence(vector<int>& nums) {
        int M = *max_element(nums.begin(), nums.end()) - *min_element(nums.begin(), nums.end()) + 1;
        vector<bool> is_prime(M+1, true);
        is_prime[0] = false;
        is_prime[1] = false;
        for (int i = 2; i <= int(sqrt(M)); ++i) {
            if (is_prime[i])
                for (int j = i*i; j <= M; j += i)
                    is_prime[j] = false;
        }
        
        int n = nums.size();
        vector<vector<int>> dp(n+1, vector<int>(n+1, -1));
        function<int(int, int)> solve = [&](int i, int j) {
            if (i == n)
                return 0;
            
            if (dp[i][j] != -1)
                return dp[i][j];
            
            int result = 0;
            if (j == n || is_prime[abs(nums[i] - nums[j])])
                result = max(result, solve(i+1, i) + 1);
            
            result = max(result, solve(i+1, j));
            dp[i][j] = result;
            return result;
        };

        return solve(0, n);
    }
};
