class Solution {
public:
    int maxScore(vector<int>& parent, vector<int>& op, vector<int>& score) {
        int n = parent.size();
        vector<vector<int>> tree(n);
        for (int i = 1; i < n; ++i) {
            tree[i].push_back(parent[i]);
            tree[parent[i]].push_back(i);
        }
        
        function<int(int, int)> dfs = [&](int node, int parent) {
            int result = score[node], min_score = INT_MAX;
            for (int child : tree[node]) {
                if (child == parent)
                    continue;
                
                int subtree_score = dfs(child, node);
                result += subtree_score;
                min_score = min(min_score, subtree_score);
            }
            
            if (min_score != INT_MAX && (op[node] == 1 || min_score < 0))
                result -= min_score;
            
            return result;
        };

        return dfs(0, -1);
    }
};
