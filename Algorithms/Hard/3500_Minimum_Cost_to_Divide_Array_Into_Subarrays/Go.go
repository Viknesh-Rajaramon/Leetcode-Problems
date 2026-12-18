package main

func minimumCost(nums []int, cost []int, k int) int64 {
	n := len(nums)
	s, c := make([]int, n+1), make([]int, n+1)
	for i := range n {
		s[i+1] = s[i] + nums[i]
		c[i+1] = c[i] + cost[i]
	}

	f, q, head, tail := make([]int64, n+1), make([]int, n+1), 0, 1
	for i := 1; i <= n; i++ {
		slope := s[i] + k
		for tail-head >= 2 {
			a, b := q[head], q[head+1]
			if f[b]-f[a] > int64(slope*(c[b]-c[a])) {
				break
			}

			head++
		}

		j := q[head]
		f[i] = f[j] + int64(s[i]*(c[i]-c[j])+k*(c[n]-c[j]))
		for tail-head >= 2 {
			a, b := q[tail-2], q[tail-1]
			if (f[b]-f[a])*int64(c[i]-c[b]) < (f[i]-f[b])*int64(c[b]-c[a]) {
				break
			}

			tail--
		}

		q[tail] = i
		tail++
	}

	return f[n]
}
