class Solution {
public:
    int nthUglyNumber(int n, int a, int b, int c) {
        long long ab = 1LL * a / gcd(a, b) * b, ac = 1LL * a / gcd(a, c) * c, bc = 1LL * b / gcd(b, c) * c;
        long long abc = 1LL * ab / gcd(ab, c) * c;
        long long low = 1, high = 2 * 1e9;
        while (low < high) {
            long long mid = (low+high) >> 1;
            int count = mid / a + mid / b + mid / c - mid / ab - mid / ac - mid / bc + mid / abc;
            if (count >= n)
                high = mid;
            else
                low = mid+1;
        }
        
        return low;
    }
};
