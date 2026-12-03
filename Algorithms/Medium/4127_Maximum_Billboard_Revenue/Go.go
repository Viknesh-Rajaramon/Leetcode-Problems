package main

func maxRevenue(positions []int, revenue []int, gap int, boost int) int64 {
	n := len(positions)
	prefix, suffix, l := make([]int, n+1), make([]int, n+1), 0
	for i := range n {
		for l < i && positions[i]-positions[l] >= gap {
			l++
		}

		prefix[i+1] = max(prefix[i], revenue[i]+prefix[l])
	}

	r := n - 1
	for i := n - 1; i >= 0; i-- {
		for r > i && positions[r]-positions[i] >= gap {
			r--
		}

		suffix[i] = max(suffix[i+1], revenue[i]+suffix[r+1])
	}

	result := int64(prefix[n])
	l, r = 0, 0
	for i := range n {
		for l < i && positions[i]-positions[l] >= 2*gap {
			l++
		}

		r = max(r, i+1)
		for r < n && positions[r]-positions[i] < 2*gap {
			r++
		}

		result = max(result, int64(revenue[i]*boost+prefix[l]+suffix[r]))
	}

	return result
}
