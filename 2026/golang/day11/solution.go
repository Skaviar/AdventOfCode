package day11

import (
	"strconv"
	"strings"
)

type Instruction struct {
	operation string
	value     int
	condition string
	threshold int
}

func parseInput(input []string) []Instruction {
	instructions := make([]Instruction, 0)

	for _, line := range input {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		instruction := Instruction{}

		if fields[2] == "acc" {
			instruction.operation = "+"
			instruction.value, _ = strconv.Atoi(fields[4])
		} else {
			instruction.operation = "-"
			instruction.value, _ = strconv.Atoi(fields[2])
		}

		if len(fields) == 9 {
			instruction.condition = fields[7]
			instruction.threshold, _ = strconv.Atoi(fields[8])
		}

		instructions = append(instructions, instruction)
	}

	return instructions
}

func calculate(acc int, instructions []Instruction) int {
	for _, instruction := range instructions {
		switch instruction.condition {
		case "<":
			if acc >= instruction.threshold {
				continue
			}
		case ">":
			if acc <= instruction.threshold {
				continue
			}
		}

		switch instruction.operation {
		case "+":
			acc += instruction.value
		case "-":
			acc = instruction.value - acc
		}
	}

	return acc
}

func Part1(input []string) any {
	instructions := parseInput(input)
	return calculate(2026, instructions)
}

func Part2(input []string) any {
	// TODO: Solve part 2.
	return "not implemented"
}
