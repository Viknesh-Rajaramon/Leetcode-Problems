package main

func extremumRatioSum(nums []int) float64 {
	var solve func(l, r int) float64
	solve = func(l, r int) float64 {
		if l == r {
			return 1.0
		}

		mid := (l + r) >> 1
		result := solve(l, mid) + solve(mid+1, r)
		l_min, l_max := []int{nums[mid]}, []int{nums[mid]}
		for i := mid - 1; i >= l; i-- {
			l_min = append(l_min, min(l_min[len(l_min)-1], nums[i]))
			l_max = append(l_max, max(l_max[len(l_max)-1], nums[i]))
		}

		r_min, r_max := []int{nums[mid+1]}, []int{nums[mid+1]}
		for i := mid + 2; i <= r; i++ {
			r_min = append(r_min, min(r_min[len(r_min)-1], nums[i]))
			r_max = append(r_max, max(r_max[len(r_max)-1], nums[i]))
		}

		pref_r_max := make([]int, len(r_max)+1)
		for i, num := range r_max {
			pref_r_max[i+1] = pref_r_max[i] + num
		}

		pref_r_inv_min := make([]float64, len(r_min)+1)
		for i, num := range r_min {
			pref_r_inv_min[i+1] = pref_r_inv_min[i] + 1.0/float64(num)
		}

		nL, nR, p_max, p_min := mid+1-l, r-mid, 0, 0
		for i := range nL {
			for p_max < nR && r_max[p_max] <= l_max[i] {
				p_max++
			}

			for p_min < nR && r_min[p_min] >= l_min[i] {
				p_min++
			}

			if p_max <= p_min {
				result += float64(p_max) * float64(l_max[i]) / float64(l_min[i])
				result += float64(pref_r_max[p_min]-pref_r_max[p_max]) / float64(l_min[i])
			} else {
				result += float64(p_min) * float64(l_max[i]) / float64(l_min[i])
				result += float64(l_max[i]) * (pref_r_inv_min[p_max] - pref_r_inv_min[p_min])
			}
		}

		p_max, p_min = 0, 0
		for i := range nR {
			for p_max < nL && l_max[p_max] < r_max[i] {
				p_max++
			}

			for p_min < nL && l_min[p_min] > r_min[i] {
				p_min++
			}

			result += float64(min(p_max, p_min)) * float64(r_max[i]) / float64(r_min[i])
		}

		return result
	}

	return solve(0, len(nums)-1)
}
