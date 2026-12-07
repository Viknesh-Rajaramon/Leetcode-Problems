package main

import (
	"container/heap"
)

type State struct {
	cost  int
	state string
}

type PQ []State

func (p PQ) Len() int           { return len(p) }
func (p PQ) Less(i, j int) bool { return p[i].cost < p[j].cost }
func (p PQ) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }

func (p *PQ) Push(x interface{}) {
	*p = append(*p, x.(State))
}

func (p *PQ) Pop() interface{} {
	old := *p
	n := len(old)
	item := old[n-1]
	*p = old[:n-1]
	return item
}

func equal(a, b []int) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func encode(nums []int) string {
	b := make([]byte, len(nums)*4)
	for i, num := range nums {
		v := uint32(num)
		b[i*4] = byte(v >> 24)
		b[i*4+1] = byte(v >> 16)
		b[i*4+2] = byte(v >> 8)
		b[i*4+3] = byte(v)
	}
	return string(b)
}

func decode(s string, n int) []int {
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		v := uint32(s[i*4])<<24 |
			uint32(s[i*4+1])<<16 |
			uint32(s[i*4+2])<<8 |
			uint32(s[i*4+3])
		nums[i] = int(int32(v))
	}
	return nums
}

func sortArray(nums []int, pre []int, cost []int) int {
	n := len(nums)
	start, target := make([]int, n), make([]int, n)
	copy(start, nums)
	for i := range n {
		target[i] = i
	}

	if equal(start, target) {
		return 0
	}

	operations := make([][]int, 0)
	for i, length := range pre {
		if length > 1 {
			operations = append(operations, []int{length, cost[i]})
		}
	}

	distances, start_key, target_key := make(map[string]int), encode(start), encode(target)
	distances[start_key] = 0

	p := &PQ{{0, start_key}}
	heap.Init(p)
	for p.Len() > 0 {
		item := heap.Pop(p).(State)
		current_cost, state_key := item.cost, item.state
		if current_cost > distances[state_key] {
			continue
		}

		if state_key == target_key {
			return current_cost
		}

		state := decode(state_key, n)
		for _, op := range operations {
			length := op[0]
			if length > n {
				continue
			}

			next_state := make([]int, n)
			copy(next_state, state)
			for i := range length / 2 {
				next_state[i], next_state[length-1-i] = next_state[length-1-i], next_state[i]
			}

			next_key, next_cost := encode(next_state), current_cost+op[1]
			old_cost, exists := distances[next_key]
			if !exists || next_cost < old_cost {
				distances[next_key] = next_cost
				heap.Push(p, State{next_cost, next_key})
			}
		}
	}

	return -1
}
