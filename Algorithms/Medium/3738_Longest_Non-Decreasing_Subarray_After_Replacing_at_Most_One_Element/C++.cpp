class Solution {
public:
    int longestSubarray(vector<int>& nums) {
        int n = nums.size();
        if (n <= 2)
            return n;
        
        int result = 2, p = (nums[0] <= nums[1]) ? -1 : 0;
        int j = p+1;
        for (int i = 2; i < n; ++i) {
            if (nums[i-1] <= nums[i])
                continue;

            result = max(result, i-p);
            if (nums[i-2] <= nums[i] || (i+1 < n && nums[i-1] <= nums[i+1]))
                p = j;
            else
                p = i-1;

            j = i;
        }

        if (p < 0)
            return n;

        result = max(result, n-p);
        return result;
    }
};
