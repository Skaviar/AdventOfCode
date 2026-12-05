package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type PartFunc func(input []string) any

type Solution struct {
	Part1 PartFunc
	Part2 PartFunc
}

// Run reads the day's input and executes each implemented part.
func Run(day int, solution Solution) error {
	path := fmt.Sprintf("day%02d/input.txt", day)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read day %02d input: %w", day, err)
	}

	input := strings.TrimSuffix(string(data), "\n")
	lines := strings.Split(input, "\n")

	fmt.Printf("Day %02d\n", day)
	runPart(1, solution.Part1, lines)
	runPart(2, solution.Part2, lines)
	return nil
}

func runPart(part int, fn PartFunc, input []string) {
	if fn == nil {
		return
	}

	start := time.Now()
	result := fn(input)
	elapsed := time.Since(start)

	fmt.Printf("Part %d: %v (%v)\n", part, result, elapsed)
}
