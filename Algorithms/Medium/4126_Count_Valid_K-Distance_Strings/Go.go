package main

func countValidStrings(n int, k int) int {
	mod_pow := func(base, power, mod int) int {
		if mod == 1 {
			return 0
		}

		result := 1
		base = base % mod
		for power > 0 {
			if power%2 == 1 {
				result = (result * base) % mod
			}

			base = base * base % mod
			power >>= 1
		}

		return result
	}

	mod := int(1e9 + 7)
	return mod_pow(26, k, mod) * mod_pow(25, n-k, mod) % mod
}
