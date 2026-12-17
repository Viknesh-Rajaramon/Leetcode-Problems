package main

func longestArithmetic(nums []int) int {
	result, n, l, r, prev := 3, len(nums), 0, 2, nums[1]
	d := prev - nums[0]
	for r < n {
		curr := nums[r]
		d2 := curr - prev
		if d2 == d {
			prev = curr
			r++
			continue
		}

		two_d := d << 1
		if r+1 < n && (nums[r+1]-prev) == two_d {
			i, i_prev := r+2, nums[r+1]
			for i < n && nums[i]-i_prev == d {
				i_prev = nums[i]
				i++
			}

			result = max(result, i-l)
			if i > r+2 {
				l, r, prev = r+1, i, i_prev
				if n-l+2 <= result {
					return result
				}

				continue
			}
		} else if l > 1 && (nums[l]-nums[l-2]) == two_d {
			result = max(result, r-l+2)
		} else {
			result = max(result, r-l+1)
		}

		d, l, prev = d2, r-1, curr
		if n-l+2 <= result {
			return result
		}

		r++
	}

	if l > 1 && (nums[l]-nums[l-2]) == (d<<1) {
		result = max(result, n-l+2)
	} else {
		if l > 0 {
			l--
		}

		result = max(result, n-l)
	}

	return result
}
