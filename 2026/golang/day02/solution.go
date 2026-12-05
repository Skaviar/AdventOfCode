package day02

import (
	"aoc-2026/utils"
	"slices"
	"strings"
)

func Part1(inputs []string) any {
	input := strings.Join(inputs, "")
	colors := []string{"r", "o", "y", "g", "b", "v"}
	counter := make(map[string]map[string]int, 6)
	for _, c := range colors {
		counter[c] = map[string]int{}
	}

	for _, a := range colors {
		for _, b := range colors {
			diff := slices.Index(colors, b) - slices.Index(colors, a)
			if diff < 1 {
				diff += 6
			}
			counter[a][b] = diff
		}
	}

	curr := "r"
	res := 0
	for _, i := range input {
		res += counter[curr][string(i)]
		curr = string(i)
	}

	return res
}

func Part2(inputs []string) any {
	input := strings.Join(inputs, "")
	frequencies := utils.Frequencies([]rune(input))

	colors := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	counter := make(map[rune]map[rune]int, 6)
	for _, c := range colors {
		counter[c] = map[rune]int{}
	}

	for i, a := range colors {
		for j, b := range colors {
			diff := j - i
			if diff < 1 {
				diff += 6
			}
			counter[a][b] = diff
		}
	}

	// slices.Reverse(colors)
	res := 0
	curr := 'r'
	i := 0
	for {
		//reverse iteration
		i = (i + 6) % 6
		c := colors[i]
		count, _ := frequencies[c]

		if count != 0 {
			res += counter[curr][c] + 6*(count-1)
			curr = c
		}

		i--

		if i == 0 {
			return res
		}
	}
}
