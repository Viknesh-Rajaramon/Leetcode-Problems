package main

func minimumBuckets(hamsters string) int {
	result, n, i := 0, len(hamsters), 0
	for i < n {
		if hamsters[i] == 'H' {
			if i+1 < n && hamsters[i+1] == '.' {
				result++
				i += 2
			} else if i > 0 && hamsters[i-1] == '.' {
				result++
			} else {
				return -1
			}
		}

		i++
	}

	return result
}
