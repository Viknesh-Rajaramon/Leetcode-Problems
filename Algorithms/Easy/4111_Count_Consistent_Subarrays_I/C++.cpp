class Solution {
public:
    int countConsistent(vector<int>& nums) {
        int result = 0, n = nums.size();
        for (int i = 0; i < n; ++i) {
            int min_ = nums[i], curr = nums[i];
            for (int j = i; j < n; ++j) {
                curr &= nums[j];
                min_ = min(min_, nums[j]);
                if (curr == min_)
                    ++result;
            }
        }

        return result;
    }
};
