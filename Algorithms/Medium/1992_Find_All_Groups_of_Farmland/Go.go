package main

func findFarmland(land [][]int) [][]int {
	result, m, n := make([][]int, 0), len(land), len(land[0])
	for r := range m {
		for c := range n {
			if land[r][c] == 0 {
				continue
			}

			x, y := r, c
			for x < m && land[x][c] == 1 {
				y = c
				for y < n && land[x][y] == 1 {
					land[x][y] = 0
					y++
				}

				x++
			}

			result = append(result, []int{r, c, x - 1, y - 1})
		}
	}

	return result
}
