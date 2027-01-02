package main

func secondHighest(s string) int {
	first, second := -1, -1
	for _, c := range s {
		if c < '0' || c > '9' {
			continue
		}

		num := int(c - '0')
		if num > first {
			second, first = first, num
		} else if second < num && num < first {
			second = num
		}
	}

	return second
}
