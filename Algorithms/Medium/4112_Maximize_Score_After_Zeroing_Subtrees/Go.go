package main

import (
	"math"
)

func maxScore(parent []int, op []int, score []int) int {
	n := len(parent)
	tree := make([][]int, n)
	for i := 1; i < n; i++ {
		tree[i] = append(tree[i], parent[i])
		tree[parent[i]] = append(tree[parent[i]], i)
	}

	var dfs func(int, int) int
	dfs = func(node, parent int) int {
		result, min_score := score[node], math.MaxInt
		for _, child := range tree[node] {
			if child == parent {
				continue
			}

			subtree_score := dfs(child, node)
			result += subtree_score
			min_score = min(min_score, subtree_score)
		}

		if min_score != math.MaxInt && (op[node] == 1 || min_score < 0) {
			result -= min_score
		}

		return result
	}

	return dfs(0, -1)
}
