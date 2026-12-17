class Solution {
public:
    int longestArithmetic(vector<int>& nums) {
        int result = 3, n = nums.size(), l = 0, r = 2, prev = nums[1];
        int d = prev - nums[0];
        while (r < n) {
            int curr = nums[r];
            int d2 = curr - prev;
            if (d2 == d) {
                prev = curr;
                ++r;
                continue;
            }

            int two_d = d << 1;
            if (r+1 < n && (nums[r+1] - prev) == two_d) {
                int i = r+2, i_prev = nums[r+1];
                while (i < n && nums[i] - i_prev == d) {
                    i_prev = nums[i];
                    ++i;
                }
                
                result = max(result, i-l);
                if (i > r+2) {
                    l = r+1;
                    r = i;
                    prev = i_prev;
                    if (n-l+2 <= result)
                        return result;
                    
                    continue;
                }
            } else if (l > 1 && (nums[l] - nums[l-2]) == two_d) {
                result = max(result, r-l+2);
            } else {
                result = max(result, r-l+1);
            }

            d = d2;
            l = r-1;
            prev = curr;
            if (n-l+2 <= result)
                return result;
            
            ++r;
        }

        if (l > 1 && (nums[l] - nums[l-2]) == (d << 1))
            result = max(result, n-l+2);
        else
            result = max(result, n-l + ((l > 0) ? 1 : 0));

        return result;
    }
};
