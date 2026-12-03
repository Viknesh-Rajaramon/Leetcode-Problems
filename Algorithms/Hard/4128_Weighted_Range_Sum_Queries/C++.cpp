class FenwickTree {
private:
    int n;
    vector<long long> tree;

public:
    FenwickTree(int n) : n(n) {
        tree.resize(n+2);
    }

    void add(int idx, long long val) {
        while (idx <= n) {
            tree[idx] += val;
            idx += idx & -idx;
        }
    }

    long long query(int idx) {
        long long res = 0;
        while (idx > 0) {
            res += tree[idx];
            idx -= idx & -idx;
        }

        return res;
    }
};

class Solution {
public:
    vector<long long> rangeWeightedSum(vector<int>& nums, vector<vector<int>>& queries) {
        int n = nums.size();
        FenwickTree tree(n), weighted_tree(n);
        for (int i = 0; i < n; ++i) {
            tree.add(i+1, nums[i]);
            weighted_tree.add(i+1, 1LL * (i+1) * nums[i]);
        }

        vector<long long> result;
        for (vector<int>& q : queries) {
            if (q[0] == 1) {
                int dx = q[2] - nums[q[1]];
                nums[q[1]] = q[2];
                tree.add(q[1]+1, dx);
                weighted_tree.add(q[1]+1, 1LL * (q[1]+1) * dx);
            } else {
                long long x = tree.query(q[2]+1) - tree.query(q[1]);
                long long y = weighted_tree.query(q[2]+1) - weighted_tree.query(q[1]);
                result.push_back(y - x * q[1]);
            }
        }

        return result;
    }
};
