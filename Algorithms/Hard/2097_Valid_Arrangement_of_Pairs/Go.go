package main

func validArrangement(pairs [][]int) [][]int {
	adj, deg := make(map[int][]int), make(map[int]int)
	for _, pair := range pairs {
		adj[pair[1]] = append(adj[pair[1]], pair[0])
		deg[pair[1]]++
		deg[pair[0]]--
	}

	start := 0
	for v, d := range deg {
		if d == 1 {
			start = v
			break
		}

		start = v
	}

	result, stack, prev := make([][]int, 0), []int{start}, -1
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		if len(adj[v]) > 0 {
			stack = append(stack, adj[v][len(adj[v])-1])
			adj[v] = adj[v][:len(adj[v])-1]
		} else if prev == -1 {
			prev = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
		} else {
			curr := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			result = append(result, []int{prev, curr})
			prev = curr
		}
	}

	return result
}
