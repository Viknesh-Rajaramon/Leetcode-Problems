package main

func extremumRatioSum(nums []int) float64 {
	result, n := float64(0.0), len(nums)
	for i := range n {
		maxi, mini := nums[i], nums[i]
		for j := i; j < n; j++ {
			mini = min(mini, nums[j])
			maxi = max(maxi, nums[j])
			result += float64(maxi) / float64(mini)
		}
	}

	return result
}
