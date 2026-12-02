class Solution {
public:
    long long countConsistent(vector<int>& nums) {
        int n = nums.size();
        vector<int> l(n, -1), r(n, n), stack;
        for (int i = 0; i < n; ++i) {
            while (!stack.empty() && (nums[stack.back()] & nums[i]) == nums[i] && nums[stack.back()] != nums[i])
                stack.pop_back();
            
            if (!stack.empty())
                l[i] = stack.back();
            
            stack.push_back(i);
        }
        
        long long result = 0;
        stack.clear();
        for (int i = n-1; i >= 0; --i) {
            while (!stack.empty() && (nums[stack.back()] & nums[i]) == nums[i])
                stack.pop_back();
            
            if (!stack.empty())
                r[i] = stack.back();
            
            result += 1LL * (r[i] - i) * (i - l[i]);
            stack.push_back(i);
        }
        
        return result;
    }
};
