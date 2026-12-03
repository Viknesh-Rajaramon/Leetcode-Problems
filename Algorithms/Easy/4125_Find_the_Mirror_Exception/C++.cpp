class Solution {
public:
    int findMirrorException(vector<int>& nums) {
        function<int(int)> reverse_num = [&](int x) {
            int num = 0;
            while (x > 0) {
                num = num*10 + x%10;
                x /= 10;
            }
            
            return num;
        };
        
        unordered_set<int> s(nums.begin(), nums.end());
        for (int num : s)
            if (!s.count(reverse_num(num)))
                return num;

        return -1;
    }
};
