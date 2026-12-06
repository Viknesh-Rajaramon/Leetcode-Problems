class Solution {
public:
    vector<int> rearrangeArray(vector<int>& nums, long long k) {
        long long prefix_sum = 0;
        int n = nums.size();
        for (int i = 0; i < n; ++i) {
            prefix_sum += nums[i];
            if (prefix_sum == k) {
                int j = i+1;
                while (j < n && nums[j] == nums[i])
                    ++j;

                if (j < n) {
                    swap(nums[i], nums[j]);
                    return nums;
                }

                j = i-1;
                while (j >= 0 and nums[j] == nums[i])
                    --j;

                if (i == n-1 || j < 0)
                    return vector<int>{};
                
                swap(nums[j], nums[i+1]);
                return nums;
            }
        }

        return nums;
    }
};
