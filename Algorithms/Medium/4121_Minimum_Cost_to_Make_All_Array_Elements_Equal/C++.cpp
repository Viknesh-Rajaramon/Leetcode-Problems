class Solution {
public:
    long long minCost(vector<int>& nums) {
        bool flag = true;
        for (int num : nums) {
            if (num != nums[0]) {
                flag = false;
                break;
            }
        }

        if (flag)
            return 0;
        
        long long result = LLONG_MAX;
        int n = nums.size(), l = 0;
        while (l < n) {
            int r = l;
            while (r+1 < n && nums[r+1] == nums[l])
                ++r;
            
            if (r >= 1 && l <= n-2)
                result = min(result, 1LL * (n - (r - l + 1)) * nums[l]);
            
            l = r+1;
        }
        
        return result;
    }
};
