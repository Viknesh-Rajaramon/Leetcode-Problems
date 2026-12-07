package main

func minOperations(nums []int) int {
	n, graph := len(nums), make(map[int][]int)
	for i := range n / 2 {
		x, y := nums[i], nums[n-1-i]
		if x != y {
			graph[x] = append(graph[x], y)
			graph[y] = append(graph[y], x)
		}
	}

	result, visited := 0, make(map[int]bool)
	for x := range graph {
		if visited[x] {
			continue
		}

		visited[x] = true
		stack, size := []int{x}, 0
		for len(stack) > 0 {
			u := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			size++
			for _, v := range graph[u] {
				if !visited[v] {
					visited[v] = true
					stack = append(stack, v)
				}
			}
		}

		result += size - 1
	}

	return result
}
