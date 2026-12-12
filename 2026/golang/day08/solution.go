package day08

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

var seed string
var start, lenOfPassword int
var extendedSeed string
var slots []int

func parseInput(input []string) (string, int, int) {
	i, _ := strconv.Atoi(strings.Split(input[1], ": ")[1])
	j, _ := strconv.Atoi(strings.Split(input[2], ": ")[1])
	return strings.Split(input[0], ": ")[1], i - 1, j
}

func createLongerString() {
	extendedSeedRune := []rune(seed)
	curr, repeaterLength := 0, 1
	for len(extendedSeedRune) < lenOfPassword+start+1 {
		end := curr + repeaterLength
		for i := end - 1; i >= curr; i-- {
			extendedSeedRune = append(extendedSeedRune, extendedSeedRune[i])
		}
		curr += 1
		repeaterLength += 1
	}
	extendedSeed = string(extendedSeedRune)
}

func Part1(input []string) any {
	seed, start, lenOfPassword = parseInput(input)
	// start += 100000000000000
	createLongerString()
	// fmt.Println(extendedSeed)
	return extendedSeed[start : start+lenOfPassword]
}

func createSequence() {
	slots = make([]int, 0)
	curr := len(seed)
	for i := 1; i < start+lenOfPassword; i++ {
		slots = append(slots, curr)
		curr += i
	}
	fmt.Println(slots)
}

func solveEquation(index int) int {
	// Add 1 to convert the zero-based index into the minimum
	// string length required to contain that character.
	nominator := math.Sqrt(float64(1+8*(index+1-len(seed)))) - 1
	v := math.Round(nominator / 2)

	tryC := ((v * (v + 1)) / 2) + float64(len(seed))
	tryP := ((v * (v - 1)) / 2) + float64(len(seed))
	//fmt.Println("index-> ", index, "  ", v)
	if int(tryC) < index+1 {
		return int(v) + 1
	}
	if int(tryP) >= index+1 {
		return int(v) - 1
	}
	return int(v)
}

func Part2(input []string) any {
	seed, start, lenOfPassword = parseInput(input)
	createLongerString()
	createSequence()
	prev := 0
	//fmt.Println("index", " ", "stepNumber", " ", "reversedIndex", " ", "prevIndex")

	// stepNumber := solveEquation(start)
	// prev = getPrevious(start, stepNumber)

	// stepNumber = solveEquation(prev)
	// prev = getPrevious(prev, stepNumber)

	// stepNumber = solveEquation(prev)
	// prev = getPrevious(prev, stepNumber)
	// stepNumber = solveEquation(prev)
	// prev = getPrevious(prev, stepNumber)
	// fmt.Print(string(seed[prev]))

	// start += 100000000000000
	for index := start; index < start+lenOfPassword-1; index++ {
		stepNumber := solveEquation(index)
		prev = getPrevious(index, stepNumber)
		// for prev >= len(seed) {
		// 	stepNumber = solveEquation(prev)
		// 	prev = getPrevious(prev, stepNumber)
		// }
		// fmt.Print(string(seed[prev]))
		// 	// fmt.Println(index, " ", string(extendedSeed[index]), "  ", slots[stepNumber], " ", stepNumber, string(extendedSeed[prev]))
		// 	// fmt.Println(index, " ", prev, " ", string(extendedSeed[index]), "  ", string(extendedSeed[prev]))
	}

	return prev
}

func getPrevious(index, stepNumber int) int {
	// index is index in the full string
	// stepNumber is which step wrote that

	// stepNumber is also number of characters written in that step
	numOfCharactersWritten := stepNumber
	prevStep := stepNumber - 1
	prevTotal := len(seed) + (prevStep * (prevStep + 1) / 2)

	// ppTotal := len(seed) + (((prevStep - 1) * (prevStep)) / 2)
	//indexInStep is the 0th index of character in question in that step
	//if 10 characters were written in step 10 then indexInStep = 9 means this character is at 10th position
	indexInStep := index - prevTotal
	reversedIndex := numOfCharactersWritten - indexInStep - 1

	//fmt.Println(index, " ", stepNumber, " ", reversedIndex, " ", prevStep+reversedIndex, " ", string(extendedSeed[index]), "  ", string(extendedSeed[prevStep+reversedIndex]))
	fmt.Println(index, " ", prevStep+reversedIndex, "", string(extendedSeed[index]), "  ", string(extendedSeed[prevStep+reversedIndex]))
	return prevStep + reversedIndex
}
