package main

func appealSum(s string) int64 {
	result, n, last := int64(0), len(s), make([]int, 26)
	for i := range 26 {
		last[i] = -1
	}

	for i := range n {
		c := int(s[i] - 'a')
		result += int64((i - last[c]) * (n - i))
		last[c] = i
	}

	return result
}
