class Solution {
public:
    vector<int> sortItems(int n, int m, vector<int>& group, vector<vector<int>>& beforeItems) {
        for (int i = 0; i < n; ++i) {
            if (group[i] == -1) {
                group[i] = m;
                ++m;
            }
        }

        vector<vector<int>> item_graph(n), group_graph(m);
        vector<int> item_degree(n), group_degree(m);
        for (int item = 0; item < beforeItems.size(); ++item) {
            for (int prev : beforeItems[item]) {
                if (group[prev] == group[item]) {
                    item_graph[prev].push_back(item);
                    ++item_degree[item];
                } else {
                    group_graph[group[prev]].push_back(group[item]);
                    ++group_degree[group[item]];
                }
            }
        }

        function<vector<int>(vector<vector<int>>&, vector<int> &)> order = [&](vector<vector<int>>& graph, vector<int>& degree) {
            vector<int> queue;
            for (int i = 0; i < degree.size(); ++i)
                if (degree[i] == 0)
                    queue.push_back(i);

            for (int i = 0; i < queue.size(); ++i) {
                for (int other : graph[queue[i]]) {
                    --degree[other];
                    if (degree[other] == 0)
                        queue.push_back(other);
                }
            }

            return queue.size() == graph.size() ? queue : vector<int>();
        };

        vector<int> groups = order(group_graph, group_degree);
        vector<int> items = order(item_graph, item_degree);
        if (groups.empty() || items.empty())
            return vector<int>();

        vector<vector<int>> buckets(m);
        for (int item : items)
            buckets[group[item]].push_back(item);

        vector<int> result;
        for (int identifier : groups)
            for (int item : buckets[identifier])
                result.push_back(item);

        return result;
    }
};
