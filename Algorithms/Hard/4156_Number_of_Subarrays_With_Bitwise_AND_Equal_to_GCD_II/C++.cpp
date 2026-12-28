class FenwickTree {
public:
    int n;
    vector<long long> delta, weighted;

    FenwickTree(int n) : n(n), delta(n+1, 0), weighted(n+1, 0) {}

    void add(int low, int high) {
        int i = low+1;
        while (i <= n) {
            ++delta[i];
            weighted[i] += low;
            i += i & -i;
        }

        i = high+1;
        while (i <= n) {
            --delta[i];
            weighted[i] -= high;
            i += i & -i;
        }
    }

    long long query(int idx) {
        long long res = 0;
        int i = idx;
        while (i > 0) {
            res += 1LL * idx * delta[i] - weighted[i];
            i -= i & -i;
        }

        return res;
    }
};
        
class Solution {
public:
    vector<long long> countSubarrays(vector<int>& nums, vector<vector<int>>& queries) {
        int n = nums.size(), limit = 0;
        vector<vector<pair<int, int>>> by_right(n);
        for (int i = 0; i < queries.size(); ++i) {
            auto [l, r] = pair<int, int>{queries[i][0], queries[i][1]};
            by_right[r].push_back({l, i});
            limit = max(limit, l);
        }

        FenwickTree ft(limit);
        vector<long long> result(queries.size(), 0);
        vector<tuple<int, int, int>> runs;
        long long total = 0;
        int prev = 0;
        for (int r = 0; r < n; ++r) {
            int num = nums[r];
            if (num != prev) {
                vector<tuple<int, int, int>> new_runs;
                int a = num, g = num, low = r;
                for (auto [old_a, old_g, old_low] : runs) {
                    int next_a = old_a & num;
                    if (next_a == 0)
                        break;

                    int next_g = gcd(old_g, num);
                    if (next_a != a || next_g != g) {
                        new_runs.push_back({a, g, low});
                        a = next_a;
                        g = next_g;
                    }

                    low = old_low;
                }

                new_runs.push_back({a, g, low});
                runs = move(new_runs);
                prev = num;
            }

            int high = r, block_end = -1;
            for (auto [a, g, low] : runs) {
                if (a == g) {
                    if (block_end == -1)
                        block_end = high;
                } else if (block_end != -1) {
                    if (high < block_end) {
                        total += block_end - high;
                        ft.add(high, block_end);
                    }

                    block_end = -1;
                }

                high = low;
            }

            if (block_end > high) {
                total += block_end - high;
                ft.add(high, block_end);
            }

            for (auto [l, i] : by_right[r])
                result[i] = total + r - l + 1 - ft.query(l);
        }

        return result;
    }
};
