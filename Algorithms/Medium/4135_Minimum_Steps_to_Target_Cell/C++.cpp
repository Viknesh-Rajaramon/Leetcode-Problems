class Solution {
public:
    int minStepsToTarget(vector<vector<int>>& grid, vector<int>& target) {
        int m = grid.size(), n = grid[0].size();
        vector<pair<int, int>> dirs = {{-1, 0}, {0, 1}, {1, 0}, {0, -1}};
        priority_queue<tuple<int, int, int>, vector<tuple<int, int, int>>, greater<>> min_heap;
        min_heap.push({0, target[0], target[1]});
        while (!min_heap.empty()) {
            auto [d, r, c] = min_heap.top();
            min_heap.pop();
            if (r < 0 || r >= m || c < 0 || c >= n)
                return d;
            
            for (int i = 0; i < 4; ++i) {
                if (((grid[r][c] >> i) & 1) == 0)
                    continue;
                
                int nr = r+dirs[i].first;
                int nc = c+dirs[i].second;
                min_heap.push({d+1, nr, nc});
            }
            
            grid[r][c] = 0;
        }
        
        return -1;
    }
};
