class Solution {
public:
    long long countSubarrays(vector<int>& nums) {
        long long result = 0;
        vector<vector<int>> dp;
        for (int num : nums) {
            vector<vector<int>> new_dp = {{num, num, 1}};
            for (vector<int>& old : dp) {
                int new_gcd = gcd(old[0], num), new_and = old[1] & num;
                if (new_dp.back()[0] == new_gcd and new_dp.back()[1] == new_and)
                    new_dp.back() = {new_gcd, new_and, new_dp.back()[2] + old[2]};
                else
                    new_dp.push_back({new_gcd, new_and, old[2]});
            }

            for (vector<int>& temp : new_dp)
                if (temp[0] == temp[1])
                    result += temp[2];

            dp = new_dp;
        }

        return result;
    }
};
