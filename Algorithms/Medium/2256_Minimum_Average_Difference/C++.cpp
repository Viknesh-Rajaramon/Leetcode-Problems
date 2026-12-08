class Solution {
public:
    int minimumAverageDifference(vector<int>& nums) {
        int result = 0, n = nums.size();
        long long min_val = INT_MAX, first = 0, last = 0;
        for (int num : nums)
            last += num;

        for (int i = 0; i < n; ++i) {
            first += nums[i];
            last -= nums[i];
            long long min_avg = (i != n-1) ? abs((first/(i+1)) - (last/(n-i-1))) : abs(first/(i+1));
            if (min_avg < min_val) {
                result = i;
                min_val = min_avg;
            }
        }

        return result;
    }
};
