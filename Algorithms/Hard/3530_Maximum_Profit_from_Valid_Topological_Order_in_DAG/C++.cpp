class Solution {
public:
    int maxProfit(int n, vector<vector<int>>& edges, vector<int>& score) {
        vector<int> order_by_score(n), reorder(n);
        iota(order_by_score.begin(), order_by_score.end(), 0);
        sort(order_by_score.begin(), order_by_score.end(), [&](int i, int j) {
            return score[i] < score[j];
        });

        vector<int> sorted_score(n);
        for (int new_idx = 0; new_idx < n; ++new_idx) {
            int old_idx = order_by_score[new_idx];
            reorder[old_idx] = new_idx;
            sorted_score[new_idx] = score[old_idx];
        }

        vector<int> above(n), below(n), in_deg(n);
        vector<vector<int>> above_list(n), below_list(n);
        for (vector<int>& edge : edges) {
            int a = reorder[edge[0]], b = reorder[edge[1]];
            above[b] |= 1 << a;
            below[a] |= 1 << b;
            above_list[b].push_back(a);
            below_list[a].push_back(b);
            ++in_deg[b];
        }

        vector<int> topo, ready;
        for (int i = 0; i < n; ++i)
            if (in_deg[i] == 0)
                ready.push_back(i);

        while (!ready.empty()) {
            int a = ready.back();
            ready.pop_back();
            topo.push_back(a);
            for (int b : below_list[a]) {
                above[b] |= above[a];
                --in_deg[b];
                if (in_deg[b] == 0)
                    ready.push_back(b);
            }
        }

        for (int i = topo.size()-1; i >= 0; --i) {
            int b = topo[i];
            for (int a : above_list[b])
                below[a] |= below[b];
        }

        for (int a = 0; a < n; ++a) {
            for (int b = a+1; b < n; ++b) {
                if (above[a] == above[b] && below[a] == below[b])
                    above[b] |= 1 << a;
            }
        }

        unordered_map<int, int> dp;
        dp[(1 << n) - 1] = 0;
        for (int rem_count = n; rem_count >= 1; --rem_count) {
            int pos = n-rem_count+1;
            unordered_map<int, int> next_dp;
            for (auto& [rem_mask, cur_profit] : dp) {
                if (__builtin_popcount((unsigned)rem_mask) != rem_count)
                    continue;

                for (int i = 0; i < n; ++i) {
                    int bit = 1 << i;
                    if ((rem_mask & bit) && (rem_mask & above[i]) == 0) {
                        int nxt_mask = rem_mask ^ bit, cand = cur_profit + sorted_score[i] * pos;
                        if (!next_dp.count(nxt_mask) || cand > next_dp[nxt_mask])
                            next_dp[nxt_mask] = cand;
                    }
                }
            }

            dp = move(next_dp);
        }

        return dp[0];
    }
};
