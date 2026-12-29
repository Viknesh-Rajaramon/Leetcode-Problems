package main

import (
	"math/bits"
	"sort"
)

func maxProfit(n int, edges [][]int, score []int) int {
	order_by_score, reorder := make([]int, n), make([]int, n)
	for i := range n {
		order_by_score[i] = i
	}

	sort.Slice(order_by_score, func(i, j int) bool {
		return score[order_by_score[i]] < score[order_by_score[j]]
	})

	sorted_score := make([]int, n)
	for new_idx, old_idx := range order_by_score {
		reorder[old_idx] = new_idx
		sorted_score[new_idx] = score[old_idx]
	}

	above, below, in_deg := make([]int, n), make([]int, n), make([]int, n)
	above_list, below_list := make([][]int, n), make([][]int, n)
	for _, edge := range edges {
		a, b := reorder[edge[0]], reorder[edge[1]]
		above[b] |= 1 << a
		below[a] |= 1 << b
		above_list[b] = append(above_list[b], a)
		below_list[a] = append(below_list[a], b)
		in_deg[b]++
	}

	topo, ready := make([]int, 0), make([]int, 0)
	for i, d := range in_deg {
		if d == 0 {
			ready = append(ready, i)
		}
	}

	for len(ready) > 0 {
		a := ready[len(ready)-1]
		ready = ready[:len(ready)-1]
		topo = append(topo, a)
		for _, b := range below_list[a] {
			above[b] |= above[a]
			in_deg[b]--
			if in_deg[b] == 0 {
				ready = append(ready, b)
			}
		}
	}

	for i := len(topo) - 1; i >= 0; i-- {
		b := topo[i]
		for _, a := range above_list[b] {
			below[a] |= below[b]
		}
	}

	for a := range n {
		for b := a + 1; b < n; b++ {
			if above[a] == above[b] && below[a] == below[b] {
				above[b] |= 1 << a
			}
		}
	}

	dp := map[int]int{(1 << n) - 1: 0}
	for rem_count := n; rem_count >= 1; rem_count-- {
		pos, next_dp := n-rem_count+1, make(map[int]int)
		for rem_mask, cur_profit := range dp {
			if bits.OnesCount(uint(rem_mask)) != rem_count {
				continue
			}

			for i := range n {
				bit := 1 << i
				if rem_mask&bit != 0 && rem_mask&above[i] == 0 {
					nxt_mask := rem_mask ^ bit
					cand := cur_profit + sorted_score[i]*pos
					if old, ok := next_dp[nxt_mask]; !ok || cand > old {
						next_dp[nxt_mask] = cand
					}
				}
			}
		}

		dp = next_dp
	}

	return dp[0]
}
