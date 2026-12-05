package day03

import "aoc-2026/utils"

var rows, cols = 0, 0
var layout [][]rune

func initializeLayout(input []string) [][]rune {
	layout = make([][]rune, rows)
	for r := range rows {
		layout[r] = make([]rune, cols)
	}

	for i, s := range input {
		layout[i] = []rune(s)
	}
	return layout
}

func isValid(points []utils.Pair[int, int]) bool {
	for _, p := range points {
		x, y := p.First, p.Second
		if x < 0 || x >= rows || y < 0 || y >= cols || layout[x][y] != '#' {
			return false
		}
	}
	return true
}

func checkSquare(r int, c int, l int) int {
	points := []utils.Pair[int, int]{
		{First: r, Second: c},
		{First: r, Second: c + l},
		{First: r + l, Second: c + l},
		{First: r + l, Second: c},
	}

	if !isValid(points) {
		return 0
	}

	return 1

}

func checkRotatedSquare(r int, c int, l int) int {
	count := 0
	for can := 1; can < cols-c && can < l+1; can++ {
		cross := l - can
		r1, c1 := r, c
		r2, c2 := r1+cross, c1+can
		r3, c3 := r2+can, c2-cross
		r4, c4 := r3-cross, c3-can

		points := []utils.Pair[int, int]{
			{First: r1, Second: c1},
			{First: r2, Second: c2},
			{First: r3, Second: c3},
			{First: r4, Second: c4},
		}
		if !isValid(points) {
			continue
		}

		count++
	}
	return count
}

func Part1(input []string) any {
	rows, cols = len(input), len(input[0])
	layout = initializeLayout(input)
	res := 0
	for l := 1; l < cols; l++ {
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				res += checkSquare(r, c, l)
			}
		}
	}

	return res
}

func Part2(input []string) any {
	rows, cols = len(input), len(input[0])
	layout = initializeLayout(input)
	res := 0
	for l := 1; l < cols; l++ {
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				res += checkRotatedSquare(r, c, l)
			}
		}
	}

	return res
}
