package main

func nthUglyNumber(n int, a int, b int, c int) int {
	gcd := func(a, b int) int {
		for b != 0 {
			a, b = b, a%b
		}

		return a
	}

	ab, ac, bc := a/gcd(a, b)*b, a/gcd(a, c)*c, b/gcd(b, c)*c
	abc := ab / gcd(ab, c) * c
	low, high := 1, int(2*1e9)
	for low < high {
		mid := (low + high) >> 1
		count := mid/a + mid/b + mid/c - mid/ab - mid/ac - mid/bc + mid/abc
		if count >= n {
			high = mid
		} else {
			low = mid + 1
		}
	}

	return low
}
