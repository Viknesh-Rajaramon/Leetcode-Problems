package main

func extremumRatioSum(nums []int) int64 {
	result, count, prev := int64(0), int64(0), nums[0]
	for _, num := range nums {
		if prev == num {
			count++
		} else {
			count, prev = 1, num
		}

		result += count
	}

	return result
}
