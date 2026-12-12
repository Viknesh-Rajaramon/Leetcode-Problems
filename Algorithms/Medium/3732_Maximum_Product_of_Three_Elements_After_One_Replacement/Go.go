package main

func maxProduct(nums []int) int64 {
	abs := func(x int) int {
		if x < 0 {
			return -x
		}

		return x
	}

	mx_1, mx_2 := 0, 0
	for _, num := range nums {
		num = abs(num)
		if num > mx_1 {
			mx_2, mx_1 = mx_1, num
		} else if num > mx_2 {
			mx_2 = num
		}
	}

	return int64(mx_1 * mx_2 * 100000)
}
