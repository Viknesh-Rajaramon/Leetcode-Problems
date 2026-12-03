class Solution {
public:
    long long minCost(vector<int>& nums) {
        int n = nums.size();
        long long result = nums[0] + nums[n-1];
        if (n == 2)
            return result;

        vector<int> arr(nums.begin()+1, nums.end()-1);
        sort(arr.begin(), arr.end());
        long long curr = result;
        for (int i = 0; i < n-3; i += 2) {
            curr += arr[i] + arr[i + 1];
            result = min(result, curr);
        }

        return result;
    }
};
