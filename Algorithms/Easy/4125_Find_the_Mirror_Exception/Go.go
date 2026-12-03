package main

func findMirrorException(nums []int) int {
	reverse_num := func(x int) int {
		num := 0
		for x > 0 {
			num = num*10 + x%10
			x /= 10
		}

		return num
	}

	s := make(map[int]bool)
	for _, num := range nums {
		s[num] = true
	}

	for num := range s {
		if !s[reverse_num(num)] {
			return num
		}
	}

	return -1
}
