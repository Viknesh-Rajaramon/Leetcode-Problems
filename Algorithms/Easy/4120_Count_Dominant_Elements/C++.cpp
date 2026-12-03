class Solution {
public:
    int countDominantElements(vector<int>& nums) {
        int result = 0, n = nums.size();
        if (n == 1)
            return 1;
        
        if (nums[0] >= nums[1])
            ++result;
        
        for (int i = 1; i < n-1; ++i)
            if (2*nums[i] >= nums[i-1] + nums[i+1])
                ++result;

        if (nums[n-1] >= nums[n-2])
            ++result;
        
        return result;
    }
};
