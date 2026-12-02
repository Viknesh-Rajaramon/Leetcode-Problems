package main

func maxDifference(nums []int) int64 {
	result, dp := int64(nums[len(nums)-1]), int64(0)
	for i := len(nums) - 2; i >= 0; i-- {
		one := int64(nums[i])
		if nums[i]%3 != 0 {
			one += result
		} else {
			one -= result
		}

		two := int64(nums[i] + nums[i+1])
		if (nums[i]+nums[i+1])%3 != 0 {
			two += dp
		} else {
			two -= dp
		}

		dp = result
		result = max(one, two)
	}

	return result
}
