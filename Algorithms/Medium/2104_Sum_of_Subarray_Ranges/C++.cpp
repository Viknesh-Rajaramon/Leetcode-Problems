class Solution {
public:
    long long subArrayRanges(vector<int>& nums) {
        long long result = 0;
        int n = nums.size();
        vector<int> stack;
        for (int r = 0; r <= n; ++r) {
            while (!stack.empty() && (r == n || nums[stack.back()] >= nums[r])) {
                int mid = stack.back();
                stack.pop_back();
                int l = (!stack.empty()) ? stack.back() : -1;
                result -= 1LL * nums[mid] * (mid-l) * (r-mid);
            }

            stack.push_back(r);
        }

        stack.clear();
        for (int r = 0; r <= n; ++r) {
            while (!stack.empty() && (r == n || nums[stack.back()] <= nums[r])) {
                int mid = stack.back();
                stack.pop_back();
                int l = (!stack.empty()) ? stack.back() : -1;
                result += 1LL * nums[mid] * (mid-l) * (r-mid);
            }

            stack.push_back(r);
        }

        return result;
    }
};
