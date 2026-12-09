package main

func matchReplacement(s string, sub string, mappings [][]byte) bool {
	idx := func(c byte) int {
		if '0' <= c && c <= '9' {
			return int(c - '0')
		}

		if 'A' <= c && c <= 'Z' {
			return int(c - 'A' + 10)
		}

		return int(c - 'a' + 36)
	}

	m, n, allowed := len(s), len(sub), make([]uint64, 62)
	for i := range 62 {
		allowed[i] = uint64(1) << i
	}

	for _, p := range mappings {
		allowed[idx(p[0])] |= uint64(1) << idx(p[1])
	}

	for i := range m - n + 1 {
		for j := range n {
			if (allowed[idx(sub[j])] & (uint64(1) << idx(s[i+j]))) == 0 {
				break
			}

			if j == n-1 {
				return true
			}
		}
	}

	return false
}
