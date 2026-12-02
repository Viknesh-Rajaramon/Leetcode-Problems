package main

import (
	"sort"
)

type UF struct {
	parent []int
	size   []int
}

func NewUF(n int) *UF {
	parent, size := make([]int, n), make([]int, n)
	for i := range n {
		parent[i] = i
		size[i] = 0
	}

	return &UF{
		parent: parent,
		size:   size,
	}
}

func (uf *UF) find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.find(uf.parent[x])
	}

	return uf.parent[x]
}

func (uf *UF) union(x, y int) {
	x, y = uf.find(x), uf.find(y)
	if x == y {
		return
	}

	if uf.size[x] < uf.size[y] {
		x, y = y, x
	}

	uf.parent[y] = x
	if uf.size[x] == uf.size[y] {
		uf.size[x]++
	}
}

func smallestStringWithSwaps(s string, pairs [][]int) string {
	n := len(s)
	uf := NewUF(n)
	for _, p := range pairs {
		uf.union(p[0], p[1])
	}

	letters := make(map[int][]byte)
	for i := range n {
		r := uf.find(i)
		letters[r] = append(letters[r], s[i])
	}

	for root := range letters {
		chars := letters[root]
		sort.Slice(chars, func(i, j int) bool {
			return chars[i] > chars[j]
		})

		letters[root] = chars
	}

	result := make([]byte, n)
	for i := range n {
		root := uf.find(i)
		chars := letters[root]
		result[i] = chars[len(chars)-1]
		letters[root] = chars[:len(chars)-1]
	}

	return string(result)
}
