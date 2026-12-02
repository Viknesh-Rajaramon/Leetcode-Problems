class Solution {
public:
    long long maxDifference(vector<int>& nums) {
        long long result = nums.back(), dp = 0;
	    for (int i = nums.size()-2; i >= 0; --i) {
            long long one = nums[i] + ((nums[i]%3 != 0) ? result : - result);
            long long two = nums[i] + nums[i+1] + (((nums[i]+nums[i+1])%3 != 0) ? dp : - dp);
            dp = result;
            result = max(one, two);
        }

        return result;
    }
};
