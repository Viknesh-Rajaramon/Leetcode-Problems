class Solution {
public:
    long long extremumRatioSum(vector<int>& nums) {
        long long result = 0, count = 0;
        int prev = nums[0];
        for (int num : nums) {
            if (prev == num) {
                ++count;
            } else {
                count = 1;
                prev = num;
            }

            result += count;
        }

        return result;
    }
};
