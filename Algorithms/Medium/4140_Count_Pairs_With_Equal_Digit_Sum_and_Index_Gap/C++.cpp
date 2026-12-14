class Solution {
public:
    long long countPairs(vector<int>& nums, int d) {
        function<int(int)> digit_sum = [&](int x) {
            int res = 0;
            while (x > 0) {
                res += x%10;
                x /= 10;
            }

            return res;
        };

        long long result = 0;
        unordered_map<int, long long> sum_of_digits;
        for (int i = d; i < nums.size(); ++i) {
            ++sum_of_digits[digit_sum(nums[i-d])];
            result += sum_of_digits[digit_sum(nums[i])];
        }
        
        return result;
    }
};
