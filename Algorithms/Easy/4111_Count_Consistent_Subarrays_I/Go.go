package main

func countConsistent(nums []int) int {
	result, n := 0, len(nums)
	for i := range n {
		min_, curr := nums[i], nums[i]
		for j := i; j < n; j++ {
			curr &= nums[j]
			min_ = min(min_, nums[j])
			if curr == min_ {
				result++
			}
		}
	}

	return result
}
