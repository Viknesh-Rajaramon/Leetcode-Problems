package main

func countConsistent(nums []int) int64 {
	n := len(nums)
	l, r, stack := make([]int, n), make([]int, n), make([]int, 0)
	for i := range n {
		l[i] = -1
		r[i] = n
	}

	for i := range n {
		for len(stack) > 0 && (nums[stack[len(stack)-1]]&nums[i]) == nums[i] && nums[stack[len(stack)-1]] != nums[i] {
			stack = stack[:len(stack)-1]
		}

		if len(stack) > 0 {
			l[i] = stack[len(stack)-1]
		}

		stack = append(stack, i)
	}

	result := int64(0)
	stack = make([]int, 0)
	for i := n - 1; i >= 0; i-- {
		for len(stack) > 0 && (nums[stack[len(stack)-1]]&nums[i]) == nums[i] {
			stack = stack[:len(stack)-1]
		}

		if len(stack) > 0 {
			r[i] = stack[len(stack)-1]
		}

		result += int64((r[i] - i) * (i - l[i]))
		stack = append(stack, i)
	}

	return result
}
