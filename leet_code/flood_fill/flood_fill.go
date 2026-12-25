package flood_fill

func FloodFill(image [][]int, sr int, sc int, color int) [][]int {
	startColor := image[sr][sc]
	if startColor == color {
		return image
	}

	rows := len(image)
	cols := len(image[0])

	var dfs func(r, c int)
	dfs = func(r, c int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || image[r][c] != startColor {
			return
		}

		image[r][c] = color

		dfs(r-1, c) // up
		dfs(r+1, c) // down
		dfs(r, c-1) // left
		dfs(r, c+1) // right
	}

	dfs(sr, sc)
	return image
}
