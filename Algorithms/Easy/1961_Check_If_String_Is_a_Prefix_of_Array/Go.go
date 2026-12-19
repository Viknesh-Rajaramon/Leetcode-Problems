package main

func isPrefixString(s string, words []string) bool {
	i, j := 0, 0
	for k := range s {
		if j == len(words[i]) {
			i++
			j = 0
		}

		if i >= len(words) || s[k] != words[i][j] {
			return false
		}

		j++
	}

	return j == len(words[i])
}
