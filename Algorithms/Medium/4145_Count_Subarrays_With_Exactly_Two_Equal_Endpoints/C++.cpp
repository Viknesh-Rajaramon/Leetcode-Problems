class Solution {
public:
    int countSubarrays(vector<int>& nums) {
        unordered_set<int> s(nums.begin(), nums.end());
        return nums.size() - s.size();
    }
};
