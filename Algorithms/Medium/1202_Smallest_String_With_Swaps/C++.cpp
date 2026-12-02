class UF {
private:
    vector<int> parent, size;

public:
    UF(int n) {
        parent.resize(n);
        size.assign(n, 0);
        iota(parent.begin(), parent.end(), 0);
    }

    int find(int x) {
        if (parent[x] != x)
            parent[x] = find(parent[x]);

        return parent[x];
    }

    void unite(int x, int y) {
        x = find(x);
        y = find(y);
        if (x == y)
            return;

        if (size[x] < size[y])
            swap(x, y);

        parent[y] = x;
        if (size[x] == size[y])
            ++size[x];
    }
};

class Solution {
public:
    string smallestStringWithSwaps(string s, vector<vector<int>>& pairs) {
        int n = s.size();
        UF uf(n);
        for (auto& p : pairs)
            uf.unite(p[0], p[1]);

        unordered_map<int, vector<char>> letters;
        for (int i = 0; i < n; i++) {
            int root = uf.find(i);
            letters[root].push_back(s[i]);
        }

        for (auto& [root, chars] : letters)
            sort(chars.rbegin(), chars.rend());

        for (int i = 0; i < n; i++) {
            int root = uf.find(i);
            s[i] = letters[root].back();
            letters[root].pop_back();
        }

        return s;
    }
};
