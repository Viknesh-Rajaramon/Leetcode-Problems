package main

func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	for i := range n {
		if group[i] == -1 {
			group[i] = m
			m++
		}
	}

	item_graph, group_graph := make([][]int, n), make([][]int, m)
	item_degree, group_degree := make([]int, n), make([]int, m)
	for item, requirements := range beforeItems {
		for _, prev := range requirements {
			if group[prev] == group[item] {
				item_graph[prev] = append(item_graph[prev], item)
				item_degree[item]++
			} else {
				group_graph[group[prev]] = append(group_graph[group[prev]], group[item])
				group_degree[group[item]]++
			}
		}
	}

	order := func(graph [][]int, degree []int) []int {
		queue := make([]int, 0)
		for i, count := range degree {
			if count == 0 {
				queue = append(queue, i)
			}
		}

		for i := 0; i < len(queue); i++ {
			node := queue[i]
			for _, other := range graph[node] {
				degree[other]--
				if degree[other] == 0 {
					queue = append(queue, other)
				}
			}
		}

		if len(queue) == len(graph) {
			return queue
		}

		return []int{}
	}

	groups := order(group_graph, group_degree)
	items := order(item_graph, item_degree)
	if len(groups) == 0 || len(items) == 0 {
		return []int{}
	}

	buckets := make([][]int, m)
	for _, item := range items {
		buckets[group[item]] = append(buckets[group[item]], item)
	}

	result := make([]int, 0)
	for _, identifier := range groups {
		for _, item := range buckets[identifier] {
			result = append(result, item)
		}
	}

	return result
}
