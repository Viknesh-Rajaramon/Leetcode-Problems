class Solution {
public:
    int minOperations(vector<int>& nums) {
        int n = nums.size();
        unordered_map<int, vector<int>> graph;
        for (int i = 0; i < n/2; ++i) {
            int x = nums[i], y = nums[n-1-i];
            if (x != y) {
                graph[x].push_back(y);
                graph[y].push_back(x);
            }
        }

        int result = 0;
        unordered_set<int> visited;
        for (auto [x, _] : graph) {
            if (visited.count(x))
                continue;

            visited.insert(x);
            vector<int> stack = {x};
            int size = 0;
            while (!stack.empty()) {
                int u = stack.back();
                stack.pop_back();
                ++size;
                for (int v : graph[u]) {
                    if(!visited.count(v)) {
                        visited.insert(v);
                        stack.push_back(v);
                    }
                }
            }

            result += size-1;
        }

        return result;
    }
};
