package main

func longestSubarray(nums []int) int {
	n := len(nums)
	if n <= 2 {
		return n
	}

	result, p := 2, 0
	if nums[0] <= nums[1] {
		p--
	}

	j := p + 1
	for i := 2; i < n; i++ {
		if nums[i-1] <= nums[i] {
			continue
		}

		result = max(result, i-p)
		if nums[i-2] <= nums[i] || (i+1 < n && nums[i-1] <= nums[i+1]) {
			p = j
		} else {
			p = i - 1
		}

		j = i
	}

	if p < 0 {
		return n
	}

	result = max(result, n-p)
	return result
}
