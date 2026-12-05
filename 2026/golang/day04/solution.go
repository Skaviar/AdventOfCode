package day04

import "strings"

func numberOfInstructions(barcode string) int {
	uniques := map[rune]struct{}{}

	for _, b := range barcode {
		if b != '?' {
			uniques[b] = struct{}{}
		}
	}

	if len(uniques) < 2 {
		return 1
	}

	for window := len(uniques); window < len(barcode)+1; window++ {
		positions := []rune(strings.Repeat("?", window))
		idx := 0

		for i, c := range barcode {
			if c != '?' {
				if positions[idx] != '?' && positions[idx] != c {
					break
				}
				positions[idx] = c
			}
			idx = (idx + 1) % window
			if i == len(barcode)-1 {
				return window
			}
		}
	}
	return len(barcode)
}

func Part1(input []string) any {
	count := 0
	for _, x := range input {
		count += numberOfInstructions(x)
	}

	return count
}

func Part2(input []string) any {
	return numberOfInstructions(strings.Join(input, ""))

}
