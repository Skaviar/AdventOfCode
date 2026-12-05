package main

import (
	"flag"
	"log"

	"aoc-2026/day01"
	"aoc-2026/day02"
	"aoc-2026/day03"
	"aoc-2026/day04"
	"aoc-2026/day05"
	"aoc-2026/day06"
	"aoc-2026/day07"
	"aoc-2026/day08"
	"aoc-2026/day09"
	"aoc-2026/day10"
	"aoc-2026/day11"
	"aoc-2026/day12"
)

var solutions = map[int]Solution{
	1:  {Part1: day01.Part1, Part2: day01.Part2},
	2:  {Part1: day02.Part1, Part2: day02.Part2},
	3:  {Part1: day03.Part1, Part2: day03.Part2},
	4:  {Part1: day04.Part1, Part2: day04.Part2},
	5:  {Part1: day05.Part1, Part2: day05.Part2},
	6:  {Part1: day06.Part1, Part2: day06.Part2},
	7:  {Part1: day07.Part1, Part2: day07.Part2},
	8:  {Part1: day08.Part1, Part2: day08.Part2},
	9:  {Part1: day09.Part1, Part2: day09.Part2},
	10: {Part1: day10.Part1, Part2: day10.Part2},
	11: {Part1: day11.Part1, Part2: day11.Part2},
	12: {Part1: day12.Part1, Part2: day12.Part2},
}

func main() {
	day := flag.Int("day", 1, "Day to execute (1-12)")
	flag.Parse()

	solution, ok := solutions[*day]
	if !ok {
		log.Fatalf("day %d is not available; choose a day from 1 to 12", *day)
	}

	if err := Run(*day, solution); err != nil {
		log.Fatal(err)
	}
}
