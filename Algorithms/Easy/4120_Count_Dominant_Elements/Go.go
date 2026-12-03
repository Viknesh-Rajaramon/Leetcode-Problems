package main

func countDominantElements(nums []int) int {
	result, n := 0, len(nums)
	if n == 1 {
		return 1
	}

	if nums[0] >= nums[1] {
		result++
	}

	for i := 1; i < n-1; i++ {
		if 2*nums[i] >= nums[i-1]+nums[i+1] {
			result++
		}
	}

	if nums[n-1] >= nums[n-2] {
		result++
	}

	return result
}
