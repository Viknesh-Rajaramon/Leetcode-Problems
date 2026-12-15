class Solution {
public:
    vector<vector<int>> findFarmland(vector<vector<int>>& land) {
        vector<vector<int>> result;
        int m = land.size(), n = land[0].size();
        for (int r = 0; r < m; ++r) {
            for (int c = 0; c < n; ++c) {
                if (land[r][c] == 0)
                    continue;
                
                int x = r, y = c;
                while (x < m && land[x][c] == 1) {
                    y = c;
                    while (y < n && land[x][y] == 1) {
                        land[x][y] = 0;
                        ++y;
                    }

                    ++x;
                }
                
                result.push_back({r, c, x-1, y-1});
            }
        }
        
        return result;
    }
};
