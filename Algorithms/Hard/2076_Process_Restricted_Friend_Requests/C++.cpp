class UF {
private:
    vector<int> parent, size;
    int n, count;

public:
    UF(int n): n(n), count(n) {
        for (int i = 0; i < n; ++i) {
            parent.push_back(i);
            size.push_back(1);
        }
    }

    int find(int x) {
        if (parent[x] != x)
            parent[x] = find(parent[x]);
        
        return parent[x];
    }

    bool union_(int x, int y) {
        x = find(x);
        y = find(y);
        if (x == y)
            return false;
        
        if (size[x] < size[y])
            swap(x, y);
        
        parent[y] = x;
        size[x] += size[y];
        --count;
        return true;
    }
};

class Solution {
public:
    vector<bool> friendRequests(int n, vector<vector<int>>& restrictions, vector<vector<int>>& requests) {
        vector<bool> result;
        UF uf(n);
        for (vector<int>& req : requests) {
            int x = uf.find(req[0]), y = uf.find(req[1]);
            if (x == y) {
                result.push_back(true);
                continue;
            }

            bool check = true;
            for (vector<int>& res : restrictions) {
                int u = uf.find(res[0]), v = uf.find(res[1]);
                if ((x == u && y == v) || (x == v && y == u)) {
                    check = false;
                    break;
                }
            }
            
            if (check) {
                result.push_back(true);
                uf.union_(x, y);
            } else {
                result.push_back(false);
            }
        }

        return result;
    }
};
