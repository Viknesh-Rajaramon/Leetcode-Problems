package main

type FenwickTree struct {
	n    int
	tree []int64
}

func NewFenwickTree(n int) *FenwickTree {
	return &FenwickTree{
		n:    n,
		tree: make([]int64, n+2),
	}
}

func (ft *FenwickTree) add(idx, val int) {
	v := int64(val)
	for idx <= ft.n {
		ft.tree[idx] += v
		idx += idx & -idx
	}
}

func (ft *FenwickTree) query(idx int) int64 {
	res := int64(0)
	for idx > 0 {
		res += ft.tree[idx]
		idx -= idx & -idx
	}

	return res
}

func rangeWeightedSum(nums []int, queries [][]int) []int64 {
	n := len(nums)
	tree, weighted_tree := NewFenwickTree(n), NewFenwickTree(n)
	for i := range n {
		tree.add(i+1, nums[i])
		weighted_tree.add(i+1, (i+1)*nums[i])
	}

	result := make([]int64, 0)
	for _, q := range queries {
		if q[0] == 1 {
			dx := q[2] - nums[q[1]]
			nums[q[1]] = q[2]
			tree.add(q[1]+1, dx)
			weighted_tree.add(q[1]+1, (q[1]+1)*dx)
		} else {
			x := tree.query(q[2]+1) - tree.query(q[1])
			y := weighted_tree.query(q[2]+1) - weighted_tree.query(q[1])
			result = append(result, y-int64(q[1])*x)
		}
	}

	return result
}
