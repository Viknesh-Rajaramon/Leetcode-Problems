package main

func subArrayRanges(nums []int) int64 {
	result, n, stack := int64(0), len(nums), make([]int, 0)
	for r := range n + 1 {
		for len(stack) > 0 && (r == n || nums[stack[len(stack)-1]] >= nums[r]) {
			mid, l := stack[len(stack)-1], -1
			stack = stack[:len(stack)-1]
			if len(stack) > 0 {
				l = stack[len(stack)-1]
			}

			result -= int64(nums[mid] * (mid - l) * (r - mid))
		}

		stack = append(stack, r)
	}

	stack = make([]int, 0)
	for r := range n + 1 {
		for len(stack) > 0 && (r == n || nums[stack[len(stack)-1]] <= nums[r]) {
			mid, l := stack[len(stack)-1], -1
			stack = stack[:len(stack)-1]
			if len(stack) > 0 {
				l = stack[len(stack)-1]
			}

			result += int64(nums[mid] * (mid - l) * (r - mid))
		}

		stack = append(stack, r)
	}

	return result
}
