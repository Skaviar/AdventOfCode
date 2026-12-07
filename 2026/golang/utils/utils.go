package utils

import "strconv"

func Frequencies[T comparable](values []T) map[T]int {
	frequencies := make(map[T]int)
	for _, v := range values {
		frequencies[v]++
	}
	return frequencies
}

func ParseToInts(input []string) []int {
	var nums []int
	for _, s := range input {
		num, err := strconv.Atoi(s)
		if err != nil {
			continue
		}
		nums = append(nums, num)
	}
	return nums
}

type Pair[A any, B any] struct {
	First  A
	Second B
}

type Point [2]int
