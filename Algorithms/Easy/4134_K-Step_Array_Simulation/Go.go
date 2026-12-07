package main

func simulateArray(nums []int, k int) []int {
	n := len(nums)
	for range k {
		updated := make([]int, n)
		copy(updated, nums)
		for i := range n {
			if i > 0 && nums[i] > nums[i-1] {
				updated[i]++
			}

			if i < n-1 && nums[i] <= nums[i+1] {
				updated[i]--
			}
		}

		nums = updated
	}

	return nums
}
