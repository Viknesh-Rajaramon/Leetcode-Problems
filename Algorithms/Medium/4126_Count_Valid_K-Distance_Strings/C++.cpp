class Solution {
public:
    int countValidStrings(int n, int k) {
        function<long long(long long, int, int)> mod_pow = [&](long long base, int power, int mod) {
            if (mod == 1)
                return 0LL;

            long long result = 1LL;
            base = base % mod;
            while (power > 0) {
                if (power%2 == 1)
                    result = (result * base) % mod;

                base = base * base % mod;
                power >>= 1;
            }

            return result;
        };

        int mod = 1e9+7;
        return (int)(mod_pow(26, k, mod) * mod_pow(25, n-k, mod) % mod);
    }
};
