package main

func countSubarrays(nums []int) int64 {
	gcd := func(a, b int) int {
		for b != 0 {
			a, b = b, a%b
		}

		return a
	}

	result, dp := int64(0), make([][]int, 0)
	for _, num := range nums {
		new_dp := [][]int{{num, num, 1}}
		for _, old := range dp {
			new_gcd, new_and := gcd(old[0], num), old[1]&num
			if new_dp[len(new_dp)-1][0] == new_gcd && new_dp[len(new_dp)-1][1] == new_and {
				new_dp[len(new_dp)-1] = []int{new_gcd, new_and, new_dp[len(new_dp)-1][2] + old[2]}
			} else {
				new_dp = append(new_dp, []int{new_gcd, new_and, old[2]})
			}
		}

		for _, temp := range new_dp {
			if temp[0] == temp[1] {
				result += int64(temp[2])
			}
		}

		dp = new_dp
	}

	return result
}
