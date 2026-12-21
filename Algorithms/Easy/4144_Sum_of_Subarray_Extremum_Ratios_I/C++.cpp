class Solution {
public:
    double extremumRatioSum(vector<int>& nums) {
        double result = 0.0;
        int n = nums.size();
        for (int i = 0; i < n; ++i) {
            int maxi = nums[i], mini = nums[i];
            for (int j = i; j < n; ++j) {
                mini = min(mini, nums[j]);
                maxi = max(maxi, nums[j]);
                result += (double)maxi / mini;
            }
        }

        return result;
    }
};
