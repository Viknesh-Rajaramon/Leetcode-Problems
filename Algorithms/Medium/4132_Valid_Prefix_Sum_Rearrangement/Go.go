package main

func rearrangeArray(nums []int, k int64) []int {
	prefix_sum, n := int64(0), len(nums)
	for i := range n {
		prefix_sum += int64(nums[i])
		if prefix_sum == k {
			j := i + 1
			for j < n && nums[j] == nums[i] {
				j++
			}

			if j < n {
				nums[i], nums[j] = nums[j], nums[i]
				return nums
			}

			j = i - 1
			for j >= 0 && nums[j] == nums[i] {
				j--
			}

			if i == n-1 || j < 0 {
				return []int{}
			}

			nums[j], nums[i+1] = nums[i+1], nums[j]
			return nums
		}
	}

	return nums
}
