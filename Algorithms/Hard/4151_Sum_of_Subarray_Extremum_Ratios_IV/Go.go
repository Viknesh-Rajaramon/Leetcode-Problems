package main

import (
	"slices"
)

type UF struct {
	parent, block_left, block_right []int
	is_less                         []bool
}

func NewUF(n int) *UF {
	uf := &UF{
		parent:      make([]int, n+2),
		block_left:  make([]int, n+2),
		block_right: make([]int, n+2),
		is_less:     make([]bool, n+2),
	}

	for i := 0; i < n+2; i++ {
		uf.parent[i] = i
		uf.block_left[i] = i
		uf.block_right[i] = i
	}

	return uf
}

func (uf *UF) find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.find(uf.parent[x])
	}

	return uf.parent[x]
}

func (uf *UF) union(x, y int) {
	x, y = uf.find(x), uf.find(y)
	if x != y {
		uf.parent[y] = x
		uf.block_left[x] = min(uf.block_left[x], uf.block_left[y])
		uf.block_right[x] = max(uf.block_right[x], uf.block_right[y])
	}
}

func extremumRatioSum(nums []int) int64 {
	n, m := len(nums), slices.Max(nums)
	pos := make([]int, m+1)
	for idx, num := range nums {
		pos[num] = idx + 1
	}

	left_min, right_min, stack := make([]int, n+1), make([]int, n+1), make([]int, 0)
	for i := 1; i <= n; i++ {
		left_min[i] = 1
		right_min[i] = n
	}

	for i := 1; i <= n; i++ {
		for len(stack) > 0 && nums[stack[len(stack)-1]-1] > nums[i-1] {
			right_min[stack[len(stack)-1]] = i - 1
			stack = stack[:len(stack)-1]
		}

		if len(stack) > 0 {
			left_min[i] = stack[len(stack)-1] + 1
		}

		stack = append(stack, i)
	}

	queries_at_T := make([][]int, m+1)
	for i := 1; i <= n; i++ {
		for T := nums[i-1]; T <= m; T += nums[i-1] {
			queries_at_T[T] = append(queries_at_T[T], i)
		}
	}

	result := int64(0)
	uf := NewUF(n)
	for T := 1; T <= m; T++ {
		if T > 1 && pos[T-1] > 0 {
			idx := pos[T-1]
			uf.is_less[idx] = true
			if uf.is_less[idx-1] {
				uf.union(idx-1, idx)
			}

			if uf.is_less[idx+1] {
				uf.union(idx, idx+1)
			}
		}

		for _, i := range queries_at_T[T] {
			result += int64((i - left_min[i] + 1) * (right_min[i] - i + 1))
			if uf.is_less[i] {
				root := uf.find(i)
				prev_ge := max(uf.block_left[root]-1, left_min[i]-1)
				next_ge := min(uf.block_right[root]+1, right_min[i]+1)
				result -= int64((i - prev_ge) * (next_ge - i))
			}
		}
	}

	return result
}
