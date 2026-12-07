class Solution {
public:
    int sortArray(vector<int>& nums, vector<int>& pre, vector<int>& cost) {
        vector<int> target(nums.size());
        iota(target.begin(), target.end(), 0);

        if (nums == target)
            return 0;

        int n = nums.size();
        vector<pair<int, int>> operations;
        for (int i = 0; i < pre.size(); ++i)
            if (pre[i] > 1)
                operations.push_back({pre[i], cost[i]});

        map<vector<int>, int> dist;
        priority_queue<pair<int, vector<int>>, vector<pair<int, vector<int>>>, greater<>> pq;
        dist[nums] = 0;
        pq.push({0, nums});
        while (!pq.empty()) {
            auto [current_cost, state] = pq.top();
            pq.pop();
            if (state == target)
                return current_cost;

            if (current_cost > dist[state])
                continue;

            for (auto [length, price] : operations) {
                if (length > n)
                    continue;

                vector<int> next_state = state;
                reverse(next_state.begin(), next_state.begin() + length);
                int next_cost = current_cost + price;
                if (!dist.count(next_state) || next_cost < dist[next_state]) {
                    dist[next_state] = next_cost;
                    pq.push({next_cost, next_state});
                }
            }
        }

        return -1;
    }
};
