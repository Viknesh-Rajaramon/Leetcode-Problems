class Solution {
public:
    long long maxProduct(vector<int>& nums) {
        int mx_1 = 0, mx_2 = 0;
        for (int num : nums) {
            num = abs(num);
            if (num > mx_1) {
                mx_2 = mx_1;
                mx_1 = num;
            } else if (num > mx_2) {
                mx_2 = num;
            }
        }
        
        return 1LL * mx_1 * mx_2 * 100000;
    }
};
