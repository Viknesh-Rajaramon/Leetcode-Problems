package main

import (
	"container/heap"
)

type State struct {
	dist, r, c int
}

type PQ []State

func (p PQ) Len() int            { return len(p) }
func (p PQ) Less(i, j int) bool  { return p[i].dist < p[j].dist }
func (p PQ) Swap(i, j int)       { p[i], p[j] = p[j], p[i] }
func (p *PQ) Push(x interface{}) { *p = append(*p, x.(State)) }
func (p *PQ) Pop() interface{} {
	old := *p
	n := len(old)
	item := old[n-1]
	*p = old[:n-1]
	return item
}

func minStepsToTarget(grid [][]int, target []int) int {
	m, n := len(grid), len(grid[0])
	dirs, min_heap := [][]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}, &PQ{}

	*min_heap = append(*min_heap, State{0, target[0], target[1]})
	heap.Init(min_heap)
	for min_heap.Len() > 0 {
		curr := heap.Pop(min_heap).(State)
		if curr.r < 0 || curr.r >= m || curr.c < 0 || curr.c >= n {
			return curr.dist
		}

		for i, d := range dirs {
			if ((grid[curr.r][curr.c] >> i) & 1) == 0 {
				continue
			}

			nr, nc := curr.r+d[0], curr.c+d[1]
			heap.Push(min_heap, State{curr.dist + 1, nr, nc})
		}

		grid[curr.r][curr.c] = 0
	}

	return -1
}
