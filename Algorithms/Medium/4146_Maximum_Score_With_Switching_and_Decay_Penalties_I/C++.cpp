class Solution {
public:
    long long maxScore(vector<vector<int>>& events, vector<vector<int>>& transitionCost, vector<int>& decay) {
        int n = events.size();
        array<deque<pair<long long, long long>>, 3> hulls;
        const long long NEG_INF = -(1LL << 62);

        vector<long long> max_b_zero(3, -(1LL << 62)), pref(3), dp(3);
        for (int i = 0; i < n; i++) {
            vector<long long> entry(3);
            if (i != 0) {
                entry[0] = max(dp[1] - transitionCost[1][0], dp[2] - transitionCost[2][0]);
                entry[1] = max(dp[0] - transitionCost[0][1], dp[2] - transitionCost[2][1]);
                entry[2] = max(dp[0] - transitionCost[0][2], dp[1] - transitionCost[1][2]);
            }

            vector<long long> curr_dp(3);
            for (int s = 0; s < 3; s++) {
                if (decay[s] == 0) {
                    max_b_zero[s] = max(max_b_zero[s], entry[s] - pref[s]);
                    pref[s] += events[i][s];
                    curr_dp[s] = pref[s] + max_b_zero[s];
                } else {
                    long long m = decay[s] * (i << 1);
                    long long b = ((entry[s] - pref[s]) << 1) - 1LL * decay[s] * i * (i-1);
                    auto& dq = hulls[s];
                    while (dq.size() >= 2) {
                        auto [x1, y1] = dq[dq.size() - 2];
                        auto [x2, y2] = dq[dq.size() - 1];
                        if ((y1 - y2) * (m - x2) < (y2 - b) * (x2 - x1))
                            break;

                        dq.pop_back();
                    }

                    dq.emplace_back(m, b);
                    while (dq.size() >= 2 && (dq[0].first - dq[1].first) * i <= dq[1].second - dq[0].second)
                        dq.pop_front();

                    pref[s] += events[i][s];
                    long long best_2x = dq[0].first * i + dq[0].second + (pref[s] << 1) - 1LL * decay[s] * i * (i+1);
                    curr_dp[s] = best_2x >> 1;
                }
            }

            dp = curr_dp;
        }

        return *max_element(dp.begin(), dp.end());
    }
};
