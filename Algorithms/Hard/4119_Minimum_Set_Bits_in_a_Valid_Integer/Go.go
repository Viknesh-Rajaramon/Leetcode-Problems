package main

func minSetBits(nums []int, k int) int {
	n, BITS, sub := len(nums), 18, make(map[int]struct{})
	bit := make([]int, BITS)
	bit_to_num := func() {
		val := 0
		for i := range BITS {
			if bit[i] == k {
				val += 1 << i
			}
		}

		sub[val] = struct{}{}
	}

	num_to_bit := func(num, flag int) {
		for i := range BITS {
			if num&(1<<i) != 0 {
				bit[i] += flag
			}
		}
	}

	for i := range k {
		num_to_bit(nums[i], 1)
	}

	bit_to_num()
	for i := k; i < n; i++ {
		num_to_bit(nums[i-k], -1)
		num_to_bit(nums[i], 1)
		bit_to_num()
	}

	if _, exists := sub[0]; exists {
		return -1
	}

	arr := make([]int, 0, len(sub))
	for val := range sub {
		arr = append(arr, val)
	}

	check := func(x int) bool {
		var dfs func(start, count, mask int) bool
		dfs = func(start, count, mask int) bool {
			if count == x {
				for _, val := range arr {
					if mask&val == 0 {
						return false
					}
				}

				return true
			}

			for i := start; i < BITS; i++ {
				if dfs(i+1, count+1, mask|(1<<i)) {
					return true
				}
			}

			return false
		}

		return dfs(0, 0, 0)
	}

	low, high := 1, BITS
	for low <= high {
		mid := (low + high) >> 1
		if check(mid) {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}

	return low
}
