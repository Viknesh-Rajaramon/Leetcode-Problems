package main

type FenwickTree struct {
	n               int
	delta, weighted []int64
}

func NewFenwickTree(n int) *FenwickTree {
	return &FenwickTree{
		n:        n,
		delta:    make([]int64, n+1),
		weighted: make([]int64, n+1),
	}
}

func (ft *FenwickTree) add(low, high int) {
	i := low + 1
	for i <= ft.n {
		ft.delta[i]++
		ft.weighted[i] += int64(low)
		i += i & -i
	}

	i = high + 1
	for i <= ft.n {
		ft.delta[i]--
		ft.weighted[i] -= int64(high)
		i += i & -i
	}
}

func (ft *FenwickTree) query(idx int) int64 {
	res, i := int64(0), idx
	for i > 0 {
		res += int64(idx)*ft.delta[i] - ft.weighted[i]
		i -= i & -i
	}

	return res
}

func countSubarrays(nums []int, queries [][]int) []int64 {
	n := len(nums)
	by_right, limit := make([][][]int, n), 0
	for i, q := range queries {
		by_right[q[1]] = append(by_right[q[1]], []int{q[0], i})
		limit = max(limit, q[0])
	}

	gcd := func(a, b int) int {
		for b != 0 {
			a, b = b, a%b
		}

		return a
	}

	ft := NewFenwickTree(limit)
	result, runs, total, prev := make([]int64, len(queries)), make([][]int, 0), 0, 0
	for r, num := range nums {
		if num != prev {
			new_runs, a, g, low := make([][]int, 0), num, num, r
			for _, old := range runs {
				next_a := old[0] & num
				if next_a == 0 {
					break
				}

				next_g := gcd(old[1], num)
				if next_a != a || next_g != g {
					new_runs = append(new_runs, []int{a, g, low})
					a, g = next_a, next_g
				}

				low = old[2]
			}

			new_runs = append(new_runs, []int{a, g, low})
			runs, prev = new_runs, num
		}

		high, block_end := r, -1
		for _, run := range runs {
			if run[0] == run[1] {
				if block_end == -1 {
					block_end = high
				}
			} else if block_end != -1 {
				if high < block_end {
					total += block_end - high
					ft.add(high, block_end)
				}

				block_end = -1
			}

			high = run[2]
		}

		if block_end > high {
			total += block_end - high
			ft.add(high, block_end)
		}

		for _, q := range by_right[r] {
			result[q[1]] = int64(total+r-q[0]) + 1 - ft.query(q[0])
		}
	}

	return result
}
