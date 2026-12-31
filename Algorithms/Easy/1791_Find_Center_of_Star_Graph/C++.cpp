class Solution {
public:
    int findCenter(vector<vector<int>>& edges) {
        vector<int> edge_1 = edges[0], edge_2 = edges[1];
        if (edge_1[0] == edge_2[0] || edge_1[0] == edge_2[1])
            return edge_1[0];

        return edge_1[1];
    }
};
