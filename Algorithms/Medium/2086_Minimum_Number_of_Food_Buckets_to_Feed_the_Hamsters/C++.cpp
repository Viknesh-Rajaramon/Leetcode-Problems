class Solution {
public:
    int minimumBuckets(string hamsters) {
        int result = 0, n = hamsters.size(), i = 0;
        while (i < n) {
            if (hamsters[i] == 'H') {
                if (i+1 < n && hamsters[i+1] == '.') {
                    ++result;
                    i += 2;
                } else if (i > 0 && hamsters[i-1] == '.') {
                    ++result;
                } else {
                    return -1;
                }
            }
            
            ++i;
        }
        
        return result;
    }
};
