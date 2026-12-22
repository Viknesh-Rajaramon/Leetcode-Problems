#include <bits/stdc++.h>
using namespace std;

class UF {
public:
    vector<int> parent, block_left, block_right;
    vector<bool> is_less;

    UF(int n) {
        parent.resize(n+2);
        block_left.resize(n+2);
        block_right.resize(n+2);
        is_less.assign(n+2, false);
        iota(parent.begin(), parent.end(), 0);
        iota(block_left.begin(), block_left.end(), 0);
        iota(block_right.begin(), block_right.end(), 0);
    }

    int find(int x) {
        if (parent[x] != x)
            parent[x] = find(parent[x]);
        
        return parent[x];
    }

    void union_(int x, int y) {
        x = find(x);
        y = find(y);
        if (x != y) {
            parent[y] = x;
            block_left[x] = min(block_left[x], block_left[y]);
            block_right[x] = max(block_right[x], block_right[y]);
        }
    }
};

class Solution {
public:
    long long extremumRatioSum(vector<int>& nums) {
        int n = nums.size(), m = *max_element(nums.begin(), nums.end());
        vector<int> pos(m+1);
        for (int idx = 0; idx < n; ++idx)
            pos[nums[idx]] = idx+1;

        vector<int> left_min(n+1, 1), right_min(n+1, n), stack;
        for (int i = 1; i <= n; ++i) {
            while (!stack.empty() && nums[stack.back()-1] > nums[i-1]) {
                right_min[stack.back()] = i - 1;
                stack.pop_back();
            }

            if (!stack.empty())
                left_min[i] = stack.back()+1;

            stack.push_back(i);
        }

        vector<vector<int>> queries_at_T(m+1);
        for (int i = 1; i <= n; ++i)
            for (int T = nums[i-1]; T <= m; T += nums[i-1])
                queries_at_T[T].push_back(i);

        long long result = 0;
        UF uf(n);
        for (int T = 1; T <= m; ++T) {
            if (T > 1 && pos[T - 1] > 0) {
                int idx = pos[T - 1];
                uf.is_less[idx] = true;
                if (uf.is_less[idx-1])
                    uf.union_(idx-1, idx);

                if (uf.is_less[idx+1])
                    uf.union_(idx, idx+1);
            }

            for (int i : queries_at_T[T]) {
                result += 1LL * (i - left_min[i] + 1) * (right_min[i] - i + 1);
                if (uf.is_less[i]) {
                    int root = uf.find(i);
                    int prev_ge = max(uf.block_left[root] - 1, left_min[i] - 1);
                    int next_ge = min(uf.block_right[root] + 1, right_min[i] + 1);
                    result -= 1LL * (i - prev_ge) * (next_ge - i);
                }
            }
        }

        return result;
    }
};
