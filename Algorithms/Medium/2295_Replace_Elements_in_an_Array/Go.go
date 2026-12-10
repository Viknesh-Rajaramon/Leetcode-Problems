package main

func arrayChange(nums []int, operations [][]int) []int {
	trans := make(map[int]int)
	for i := len(operations) - 1; i >= 0; i-- {
		x, y := operations[i][0], operations[i][1]
		trans[x] = y
		if _, exists := trans[y]; exists {
			trans[x] = trans[y]
		}

	}

	for i, num := range nums {
		nums[i] = num
		if _, exists := trans[num]; exists {
			nums[i] = trans[num]
		}
	}

	return nums
}
