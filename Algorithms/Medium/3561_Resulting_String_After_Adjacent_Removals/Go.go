package main

func resultingString(s string) string {
	abs := func(x int) int {
		if x < 0 {
			return -x
		}

		return x
	}

	stack := make([]byte, 0)
	for i := range s {
		if len(stack) == 0 {
			stack = append(stack, s[i])
			continue
		}

		diff := abs(int(stack[len(stack)-1]) - int(s[i]))
		if len(stack) > 0 && (diff == 1 || diff == 25) {
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, s[i])
		}
	}

	return string(stack)
}
