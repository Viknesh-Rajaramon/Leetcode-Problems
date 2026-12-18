class Solution {
public:
    long long minimumCost(vector<int>& nums, vector<int>& cost, int k) {
        int n = nums.size();
        vector<int> s(n+1), c(n+1);
        for (int i = 0; i < n; ++i) {
            s[i+1] = s[i] + nums[i];
            c[i+1] = c[i] + cost[i];
        }

        vector<long long> f(n+1), q(n+1);
        int head = 0, tail = 1;
        for (int i = 1; i <= n; ++i) {
            int slope = s[i] + k;
            while (tail-head >= 2) {
                int a = q[head], b = q[head+1];
                if (f[b] - f[a] > 1LL * slope * (c[b] - c[a]))
                    break;
                
                ++head;
            }

            int j = q[head];
            f[i] = f[j] + 1LL * s[i] * (c[i] - c[j]) + 1LL * k * (c[n] - c[j]);
            while (tail-head >= 2) {
                int a = q[tail-2], b = q[tail-1];
                if ((1LL * (f[b] - f[a]) * (c[i] - c[b])) < (1LL * (f[i] - f[b]) * (c[b] - c[a])))
                    break;
                
                --tail;
            }
            
            q[tail] = i;
            ++tail;
        }

        return f[n];
    }
};
