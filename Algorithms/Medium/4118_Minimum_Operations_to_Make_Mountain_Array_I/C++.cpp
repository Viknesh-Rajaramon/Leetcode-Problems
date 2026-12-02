class Solution {
public:
    int minOperations(vector<int>& nums) {
        int n = nums.size();
        if (n <= 2)
            return -1;

        vector<int> left_cost(n), left_req(n);
        priority_queue<int> max_heap;
        int clamp = 0, min_val = 0;
        for (int i = 0; i < n-2; ++i) {
            int y = nums[i] - i;
            if (y < 1) {
                clamp += 1 - y;
                y = 1;
            }
            
            max_heap.push(y);
            if (max_heap.top() > y) {
                min_val += max_heap.top() - y;
                max_heap.pop();
                max_heap.push(y);
            }

            left_cost[i+1] = clamp + min_val;
            left_req[i+1] = max_heap.top() + i+1;
        }

        int result = INT_MAX;
        max_heap = priority_queue<int>();
        clamp = 0;
        min_val = 0;
        for (int j = 0; j < n-2; ++j) {
            int i = n-1-j;
            int w = nums[i] - j;
            if (w < 1) {
                clamp += 1 - w;
                w = 1;
            }
            
            max_heap.push(w);
            if (max_heap.top() > w) {
                min_val += max_heap.top() - w;
                max_heap.pop();
                max_heap.push(w);
            }

            int right_cost = clamp + min_val;
            int right_req = max_heap.top() + (j + 1);

            int h = max({nums[i-1], left_req[i-1], right_req});
            result = min(result, left_cost[i-1] + right_cost + h - nums[i-1]);
        }

        return result;
    }
};
