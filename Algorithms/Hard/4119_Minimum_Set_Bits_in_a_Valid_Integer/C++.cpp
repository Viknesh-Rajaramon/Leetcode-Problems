class Solution {
public:
    int minSetBits(vector<int>& nums, int k) {
        int n = nums.size(), BITS = 18;
        unordered_set<int> sub;
        vector<int> bit(BITS);
        function<void()> bit_to_num = [&](){
            int val = 0;
            for (int i = 0; i < BITS; ++i)
                if (bit[i] == k)
                    val += 1 << i;

            sub.insert(val);
        };

        function<void(int, int)> num_to_bit = [&](int num, int flag) {
            for (int i = 0; i < BITS; ++i)
                if ((num & (1<<i)) != 0)
                    bit[i] += flag;
        };

        for (int i = 0; i < k; ++i)
            num_to_bit(nums[i], 1);

        bit_to_num();
        for (int i = k; i < n; ++i) {
            num_to_bit(nums[i-k], -1);
            num_to_bit(nums[i], 1);
            bit_to_num();
        }

        if (sub.count(0))
            return -1;

        vector<int> arr(sub.begin(), sub.end());
        function<bool(int)> check = [&](int x) {
            function<bool(int, int, int)> dfs = [&](int start, int count, int mask) {
                if (count == x) {
                    for (int val : arr)
                        if ((mask & val) == 0)
                            return false;

                    return true;
                }

                for (int i = start; i < BITS; ++i)
                    if (dfs(i+1, count+1, mask | (1<<i)))
                        return true;

                return false;
            };

            return dfs(0, 0, 0);
        };

        int low = 1, high = BITS;
        while (low <= high) {
            int mid = (low + high) >> 1;
            if (check(mid))
                high = mid-1;
            else
                low = mid+1;
        }

        return low;
    }
};
