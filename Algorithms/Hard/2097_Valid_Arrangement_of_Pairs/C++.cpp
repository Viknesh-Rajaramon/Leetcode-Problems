class Solution {
public:
    vector<vector<int>> validArrangement(vector<vector<int>>& pairs) {
        unordered_map<int, vector<int>> adj;
        unordered_map<int, int> deg;
        for (vector<int>& pair : pairs) {
            adj[pair[1]].push_back(pair[0]);
            ++deg[pair[1]];
            --deg[pair[0]];
        }        
        
        int start = 0;
        for (auto [v, d] : deg) {
            if (d == 1) {
                start = v;
                break;
            }

            start = v;
        }
        
        vector<vector<int>> result;
        vector<int> stack = {start};
        int prev = -1;
        while (!stack.empty()) {
            int v = stack.back();
            if (!adj[v].empty()) {
                stack.push_back(adj[v].back());
                adj[v].pop_back();
            } else if (prev == -1) {
                prev = stack.back();
                stack.pop_back();
            } else {
                int curr = stack.back();
                stack.pop_back();
                result.push_back({prev, curr});
                prev = curr;
            }
        }
        
        return result;
    }
};
