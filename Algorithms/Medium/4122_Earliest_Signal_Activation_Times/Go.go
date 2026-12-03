package main

import (
	"container/heap"
)

type State struct {
	t int64
	u int
}

type PQ []State

func (p PQ) Len() int            { return len(p) }
func (p PQ) Less(i, j int) bool  { return p[i].t < p[j].t }
func (p PQ) Swap(i, j int)       { p[i], p[j] = p[j], p[i] }
func (p *PQ) Push(x interface{}) { *p = append(*p, x.(State)) }
func (p *PQ) Pop() interface{} {
	old := *p
	n := len(old)
	item := old[n-1]
	*p = old[:n-1]
	return item
}

func earliestActivationTimes(n int, edges [][]int, requiredSignals []int) []int64 {
	graph := make([][][]int, n)
	for _, edge := range edges {
		graph[edge[0]] = append(graph[edge[0]], []int{edge[1], edge[2]})
	}

	result, signal_count, min_heap := make([]int64, n), make([]int, n), &PQ{}
	for i := 1; i < n; i++ {
		result[i] = -1
	}

	heap.Init(min_heap)
	for _, edge := range graph[0] {
		heap.Push(min_heap, State{int64(edge[1]), edge[0]})
	}

	for min_heap.Len() > 0 {
		curr := heap.Pop(min_heap).(State)
		if result[curr.u] != -1 {
			continue
		}

		signal_count[curr.u]++
		if signal_count[curr.u] < requiredSignals[curr.u] {
			continue
		}

		result[curr.u] = curr.t
		for _, edge := range graph[curr.u] {
			heap.Push(min_heap, State{curr.t + int64(edge[1]), edge[0]})
		}
	}

	return result
}
