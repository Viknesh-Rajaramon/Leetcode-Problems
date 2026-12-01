package main

type UF struct {
	parent, size []int
	n, count     int
}

func Constructor(n int) UF {
	uf := UF{
		parent: make([]int, n),
		size:   make([]int, n),
		n:      n,
		count:  n,
	}

	for i := range n {
		uf.parent[i] = i
		uf.size[i] = 1
	}

	return uf
}

func (uf *UF) find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.find(uf.parent[x])
	}

	return uf.parent[x]
}

func (uf *UF) union(x, y int) bool {
	x, y = uf.find(x), uf.find(y)
	if x == y {
		return false
	}

	if uf.size[x] < uf.size[y] {
		x, y = y, x
	}

	uf.parent[y] = x
	uf.size[x] += uf.size[y]
	uf.count--
	return true
}

func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
	result, uf := make([]bool, 0), Constructor(n)
	for _, req := range requests {
		x, y := uf.find(req[0]), uf.find(req[1])
		if x == y {
			result = append(result, true)
			continue
		}

		check := true
		for _, res := range restrictions {
			u, v := uf.find(res[0]), uf.find(res[1])
			if (x == u && y == v) || (x == v && y == u) {
				check = false
				break
			}
		}

		if check {
			result = append(result, true)
			uf.union(x, y)
		} else {
			result = append(result, false)
		}
	}

	return result
}
