class Solution {
public:
    double extremumRatioSum(vector<int>& nums) {
        function<double(int, int)> solve = [&](int l, int r) {
            if (l == r)
                return 1.0;

            int mid = (l + r) >> 1;
            double result = solve(l, mid) + solve(mid+1, r);
            vector<int> l_min = {nums[mid]}, l_max = {nums[mid]};
            for (int i = mid-1; i >= l; --i) {
                l_min.push_back(min(l_min.back(), nums[i]));
                l_max.push_back(max(l_max.back(), nums[i]));
            }

            vector<int> r_min = {nums[mid+1]}, r_max = {nums[mid+1]};
            for (int i = mid+2; i <= r; ++i) {
                r_min.push_back(min(r_min.back(), nums[i]));
                r_max.push_back(max(r_max.back(), nums[i]));
            }

            vector<long long> pref_r_max = {0};
            for (int num : r_max)
                pref_r_max.push_back(pref_r_max.back() + num);

            vector<double> pref_r_inv_min = {0.0};
            for (int num : r_min)
                pref_r_inv_min.push_back(pref_r_inv_min.back() + (1.0 / num));

            int nL = mid+1-l, nR = r-mid, p_max = 0, p_min = 0;
            for (int i = 0; i < nL; ++i) {
                while (p_max < nR && r_max[p_max] <= l_max[i])
                    ++p_max;

                while (p_min < nR && r_min[p_min] >= l_min[i])
                    ++p_min;

                if (p_max <= p_min) {
                    result += p_max * (1.0 * l_max[i] / l_min[i]);
                    result += (pref_r_max[p_min] - pref_r_max[p_max]) * 1.0 / l_min[i];
                } else {
                    result += p_min * (1.0 * l_max[i] / l_min[i]);
                    result += l_max[i] * (pref_r_inv_min[p_max] - pref_r_inv_min[p_min]);
                }
            }

            p_max = 0;
            p_min = 0;
            for (int i = 0; i < nR; ++i) {
                while (p_max < nL && l_max[p_max] < r_max[i])
                    ++p_max;

                while (p_min < nL && l_min[p_min] > r_min[i])
                    ++p_min;

                result += min(p_max, p_min) * (1.0 * r_max[i] / r_min[i]);
            }

            return result;
        };

        return solve(0, nums.size()-1);
    }
};
