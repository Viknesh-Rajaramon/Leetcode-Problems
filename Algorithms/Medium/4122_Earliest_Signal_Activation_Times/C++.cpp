class Solution {
public:
    vector<long long> earliestActivationTimes(int n, vector<vector<int>>& edges, vector<int>& requiredSignals) {
        vector<vector<pair<int, int>>> graph(n);
        for (vector<int> & edge : edges)
            graph[edge[0]].push_back({edge[1], edge[2]});
        
        vector<long long> result(n, -1);
        vector<int> signal_count(n);
        priority_queue<pair<long long, int>, vector<pair<long long, int>>, greater<pair<long long, int>>> min_heap;
        result[0] = 0;
        for (auto [v, d] : graph[0])
            min_heap.push({d, v});
        
        while (!min_heap.empty()) {
            auto [t, u] = min_heap.top();
            min_heap.pop();
            if (result[u] != -1)
                continue;
            
            ++signal_count[u];
            if (signal_count[u] < requiredSignals[u])
                continue;
            
            result[u] = t;
            for (auto [v, d] : graph[u])
                min_heap.push({t+d, v});
        }

        return result;
    }
};
