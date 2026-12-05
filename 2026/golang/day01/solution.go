package day01

import (
	"aoc-2026/utils"
	"slices"
)

func Part1(input []string) any {
	numInputs := utils.ParseToInts(input)
	frequencies := utils.Frequencies(numInputs)
	values := make([]utils.Pair[int, int], 0)
	for k, v := range frequencies {
		values = append(values, utils.Pair[int, int]{First: k, Second: v})
	}

	slices.SortFunc(values, func(a, b utils.Pair[int, int]) int {
		return b.Second - a.Second
	})
	return values[0].First * values[1].First * values[2].First
}

func Part2(input []string) any {
	numInputs := utils.ParseToInts(input)
	frequencies := utils.Frequencies(numInputs)
	values := make([]utils.Pair[int, int], 0)
	for k, v := range frequencies {
		values = append(values, utils.Pair[int, int]{First: k, Second: v})
	}

	slices.SortFunc(values, func(a, b utils.Pair[int, int]) int {
		return a.Second - b.Second
	})
	return values[0].First * values[1].First * values[2].First
}
