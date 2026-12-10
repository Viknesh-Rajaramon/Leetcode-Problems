class Solution {
public:
    vector<int> arrayChange(vector<int>& nums, vector<vector<int>>& operations) {
        unordered_map<int, int> trans;
        for (int i = operations.size()-1; i >= 0; --i) {
            int x = operations[i][0], y = operations[i][1];
            trans[x] = y;
            if (trans.contains(y))
                trans[x] = trans[y];
        }
        
        for (int i = 0; i < nums.size(); ++i) {
            nums[i] = nums[i];
            if (trans.contains(nums[i]))
                nums[i] = trans[nums[i]];
        }
        
        return nums;
    }
};
