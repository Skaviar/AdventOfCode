package day05

import (
	"errors"
	"log"
	"strconv"
	"strings"
)

var computations []func(int) int
var uniques map[int]struct{}
var n int

func buildComputations(buttons []string) (res []func(int) int) {
	for _, button := range buttons {
		parsedButton := strings.TrimFunc(button, func(r rune) bool {
			return r == '[' || r == ']'
		})

		switch {
		case strings.Contains(parsedButton, "*"):
			num, err := strconv.Atoi(parsedButton[1:])
			if err != nil {
				log.Fatal(err)
			}
			res = append(res, func(curr int) int {
				return curr * num
			})

		case strings.Contains(parsedButton, "/"):
			num, err := strconv.Atoi(parsedButton[1:])
			if err != nil {
				log.Fatal(err)
			}
			res = append(res, func(curr int) int {
				if num == 0 {
					log.Fatal(errors.New("divide by zero"))
				}
				return curr / num
			})

		case strings.Contains(parsedButton, "-"):
			nums := strings.Split(parsedButton, "->")
			A, err := strconv.Atoi(nums[0])
			if err != nil {
				log.Fatal(err)
			}
			B, err := strconv.Atoi(nums[1])
			if err != nil {
				log.Fatal(err)
			}
			res = append(res, func(curr int) int {

				s := strconv.Itoa(curr)
				updatedString := strings.ReplaceAll(s, strconv.Itoa(A), strconv.Itoa(B))
				updatedNum, err := strconv.Atoi(updatedString)
				if err != nil {
					log.Fatal(err)
				}
				return updatedNum
			})

		case strings.Contains(parsedButton, "oct"):
			res = append(res, func(curr int) int {
				octStr := strconv.FormatInt(int64(curr), 8)
				updatedNum, err := strconv.Atoi(octStr)
				if err != nil {
					log.Fatal(err)
				}
				return updatedNum
			})

		case strings.Contains(parsedButton, "bksp"):
			res = append(res, func(curr int) int {
				return curr / 10
			})

		default:
			num, err := strconv.Atoi(parsedButton)
			if err != nil {
				log.Fatal(err)
			}
			res = append(res, func(curr int) int {
				return curr*10 + num
			})
		}
	}
	return res
}

func GetPossibleNumbers(curr int, i int) {
	//exit
	if i == 3 {
		uniques[curr] = struct{}{}
		return
	}

	//don't take
	GetPossibleNumbers(curr, i+1)

	//take
	for j := range computations {
		GetPossibleNumbers(computations[j](curr), i+1)
	}

}

func GetPossibleNumbersUnlimited(curr int) {
	//exit
	if _, ok := uniques[curr]; ok {
		return
	}

	if curr > 9999 {
		return
	}
	uniques[curr] = struct{}{}

	//take
	for j := range computations {
		GetPossibleNumbersUnlimited(computations[j](curr))
	}

}

func Part1(input []string) any {
	uniques = make(map[int]struct{})
	computations = buildComputations(strings.Split(input[0], " "))
	n = len(computations)
	GetPossibleNumbers(0, 0)
	res := 0
	for k := range uniques {
		res += k
	}
	return res
}

func Part2(input []string) any {
	uniques = make(map[int]struct{})
	computations = buildComputations(strings.Split(input[0], " "))
	n = len(computations)
	GetPossibleNumbersUnlimited(0)
	res := 0
	for k := range uniques {
		res += k
	}
	return res
}
