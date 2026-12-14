package main

func balancedSplits(s string, queries []string) []int {
	n, first, last := len(s), make([]int, 26), make([]int, 26)
	for i := range 26 {
		first[i] = -1
		last[i] = -1
	}

	for i, c := range s {
		m := int(c - 'a')
		if first[m] == -1 {
			first[m] = i
		}

		last[m] = i
	}

	diff := func(start, end, mid int) int {
		res := 0
		for c := start; c <= end; c++ {
			if first[c] == -1 {
				continue
			}

			if first[c] <= mid {
				res += 1
			}

			if last[c] > mid {
				res -= 1
			}
		}

		return res
	}

	result, dp := make([]int, 0), make([][]int, 26)
	for i := range 26 {
		dp[i] = make([]int, 26)
		for j := range 26 {
			dp[i][j] = -2
		}
	}

	for _, q := range queries {
		i, j := int(q[0]-'a'), int(q[1]-'a')
		if dp[i][j] == -2 {
			low, high := 0, n-2
			for low < high {
				mid := (low + high) >> 1
				if diff(i, j, mid) >= 0 {
					high = mid
				} else {
					low = mid + 1
				}
			}

			dp[i][j] = -1
			if diff(i, j, low) == 0 {
				dp[i][j] = low
			}
		}

		result = append(result, dp[i][j])
	}

	return result
}
