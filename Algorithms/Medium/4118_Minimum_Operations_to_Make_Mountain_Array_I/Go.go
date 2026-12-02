package main

import (
	"container/heap"
	"math"
)

type State struct {
	num int
}

type PQ []State

func (p PQ) Len() int            { return len(p) }
func (p PQ) Less(i, j int) bool  { return p[i].num < p[j].num }
func (p PQ) Swap(i, j int)       { p[i], p[j] = p[j], p[i] }
func (p *PQ) Push(x interface{}) { *p = append(*p, x.(State)) }
func (p *PQ) Pop() interface{} {
	old := *p
	n := len(old)
	item := old[n-1]
	*p = old[:n-1]
	return item
}

func minOperations(nums []int) int {
	n := len(nums)
	if n <= 2 {
		return -1
	}

	left_cost, left_req, max_heap, clamp, min_val := make([]int, n), make([]int, n), &PQ{}, 0, 0
	heap.Init(max_heap)
	for i := range n - 2 {
		y := nums[i] - i
		if y < 1 {
			clamp += 1 - y
			y = 1
		}

		heap.Push(max_heap, State{-y})
		if -(*max_heap)[0].num > y {
			min_val += -(*max_heap)[0].num - y
			heap.Pop(max_heap)
			heap.Push(max_heap, State{-y})
		}

		left_cost[i+1] = clamp + min_val
		left_req[i+1] = -(*max_heap)[0].num + i + 1
	}

	result := math.MaxInt
	max_heap, clamp, min_val = &PQ{}, 0, 0
	heap.Init(max_heap)
	for j := range n - 2 {
		i := n - 1 - j
		w := nums[i] - j
		if w < 1 {
			clamp += 1 - w
			w = 1
		}

		heap.Push(max_heap, State{-w})
		if -(*max_heap)[0].num > w {
			min_val += -(*max_heap)[0].num - w
			heap.Pop(max_heap)
			heap.Push(max_heap, State{-w})
		}

		right_cost := clamp + min_val
		right_req := -(*max_heap)[0].num + (j + 1)

		h := max(nums[i-1], left_req[i-1], right_req)
		result = min(result, left_cost[i-1]+right_cost+h-nums[i-1])
	}

	return result
}
