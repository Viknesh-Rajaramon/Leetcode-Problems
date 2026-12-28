package main

func findPermutationDifference(s string, t string) int64 {
	pos, idx := make([][]int, 26), make([]int, 26)
	for i := range s {
		j := int(s[i] - 'a')
		pos[j] = append(pos[j], i)
	}

	abs := func(x int) int {
		if x < 0 {
			return -x
		}

		return x
	}

	result := int64(0)
	for i := range t {
		j := int(t[i] - 'a')
		result += int64(abs(pos[j][idx[j]] - i))
		idx[j]++
	}

	return result
}
