class Solution {
public:
    int countGoodArrays(vector<int>& nums) {
        int m = *max_element(nums.begin(), nums.end())+1, mod = 1e9+7;
        vector<int> dp(m);
        for (int i = 1; i <= nums[0]; ++i)
            dp[i] = 1;

        for (int i = 1; i < nums.size(); ++i) {
            vector<int> new_dp(m);
            for (int j = 1; j <= nums[i]; ++j)
                new_dp[j] = (((dp[j-1] + dp[j]) % mod) + ((j+1 < m) ? dp[j+1] : 0)) % mod;
            
            dp = new_dp;
        }

        int result = 0;
        for (int val : dp)
            result = (result + val) % mod;

        return result;
    }
};
