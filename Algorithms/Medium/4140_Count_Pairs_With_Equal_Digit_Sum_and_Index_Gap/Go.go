package main

func countPairs(nums []int, d int) int64 {
	digit_sum := func(x int) int {
		res := 0
		for x > 0 {
			res += x % 10
			x /= 10
		}

		return res
	}

	result, sum_of_digits := int64(0), make(map[int]int64)
	for i := d; i < len(nums); i++ {
		sum_of_digits[digit_sum(nums[i-d])]++
		result += sum_of_digits[digit_sum(nums[i])]
	}

	return result
}
