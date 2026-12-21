package main

import (
	"slices"
)

func maxScore(events [][]int, transitionCost [][]int, decay []int) int64 {
	n := len(events)
	hulls, head := [3][][2]int64{}, make([]int, 3)
	max_b_zero := []int64{int64(-(1 << 62)), int64(-(1 << 62)), int64(-(1 << 62))}
	pref, dp := make([]int64, 3), make([]int64, 3)
	for i := range n {
		entry := make([]int64, 3)
		if i != 0 {
			entry[0] = max(dp[1]-int64(transitionCost[1][0]), dp[2]-int64(transitionCost[2][0]))
			entry[1] = max(dp[0]-int64(transitionCost[0][1]), dp[2]-int64(transitionCost[2][1]))
			entry[2] = max(dp[0]-int64(transitionCost[0][2]), dp[1]-int64(transitionCost[1][2]))
		}

		curr_dp := make([]int64, 3)
		for s := range 3 {
			if decay[s] == 0 {
				max_b_zero[s] = max(max_b_zero[s], entry[s]-pref[s])
				pref[s] += int64(events[i][s])
				curr_dp[s] = pref[s] + max_b_zero[s]
			} else {
				m := int64(decay[s] * (i << 1))
				b := ((entry[s] - pref[s]) << 1) - int64(decay[s]*i*(i-1))
				dq := &hulls[s]
				for len(*dq)-head[s] >= 2 {
					d := *dq
					a := d[len(d)-2]
					c := d[len(d)-1]

					if (a[1]-c[1])*(m-c[0]) < (c[1]-b)*(c[0]-a[0]) {
						break
					}

					*dq = d[:len(d)-1]
				}

				*dq = append(*dq, [2]int64{m, b})
				for len(*dq)-head[s] >= 2 {
					d := *dq
					x := d[head[s]]
					y := d[head[s]+1]

					if (x[0]-y[0])*int64(i) > y[1]-x[1] {
						break
					}

					head[s]++
				}

				dq0 := (*dq)[head[s]]
				pref[s] += int64(events[i][s])
				best_2x := dq0[0]*int64(i) + dq0[1] + (pref[s] << 1) - int64(decay[s]*i*(i+1))
				curr_dp[s] = best_2x >> 1
			}
		}

		dp = curr_dp
	}

	return slices.Max(dp)
}
