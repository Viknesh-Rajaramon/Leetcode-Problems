package main

func assignUmbrella(rain []int) []string {
	result, n, count := make([]string, 0), len(rain), 0
	for i := range n {
		if rain[i] == 0 {
			result = append(result, "None")
			continue
		}

		if i+1 < n && rain[i+1] == 1 && count <= 0 {
			result = append(result, "Alice")
			count++
		} else {
			result = append(result, "Bob")
			count--
		}
	}

	return result
}
