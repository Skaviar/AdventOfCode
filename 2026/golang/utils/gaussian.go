package utils

import (
	"fmt"
)

type result struct {
	found bool
	value []float64
}

type gaussian struct {
	matrix          [][]float64
	numOfVariables  int
	numOfDimensions int
}

func NewGaussian(equations [][]float64, numOfDimensions int) *gaussian {
	return &gaussian{
		numOfVariables:  len(equations[0]) - numOfDimensions,
		matrix:          equations,
		numOfDimensions: numOfDimensions,
	}
}

func (g *gaussian) printMatrix() {

	for r := range len(g.matrix) {
		for c := range g.numOfVariables + g.numOfDimensions {
			fmt.Printf("%0.1f ", g.matrix[r][c])
		}
		fmt.Println()
	}
	fmt.Println()

}

func (g *gaussian) Solve() [][]float64 {

	pivots := forwardElimination(g.matrix, g.numOfDimensions)
	// fmt.Println("After forward elimination")
	// g.printMatrix()
	results := backSubstitution(g.matrix, g.numOfDimensions, pivots)
	// fmt.Println("After back substitution")
	// g.printMatrix()
	return results

}

func forwardElimination(currMatrix [][]float64, numOfDimensions int) []int {

	successfulPivots := make([]int, 0)

	// if x then numOfDimension is 1
	// if x,y then numOfDimension is 2
	// if x,y,z then numOfDimension is 3
	rows, columns := len(currMatrix), len(currMatrix[0])
	r := 0
	for c := range columns - numOfDimensions {
		if r >= rows {
			break
		}
		// Find max in the column
		// if zero move ahead
		// else swap with max column value
		if ok := swapMaxRow(r, c, currMatrix); !ok {

			continue
		}
		// use it as a pivot
		pivot := currMatrix[r][c]
		// loop over all remaining till all columns are zero
		for t := r + 1; t < rows; t++ {
			target := currMatrix[t][c]
			factor := target / pivot
			// fmt.Println("  target,factor -> ", target, factor)
			for v := c; v < columns; v++ {
				currMatrix[t][v] = currMatrix[t][v] - (currMatrix[r][v] * factor)
			}
			currMatrix[t][c] = 0
		}
		successfulPivots = append(successfulPivots, c)
		r++
	}
	return successfulPivots
}

func backSubstitution(currMatrix [][]float64, numOfDimensions int, successfulPivots []int) [][]float64 {
	variables := len(currMatrix[0]) - numOfDimensions
	results := make([][]float64, variables)
	for i := range variables {
		results[i] = make([]float64, numOfDimensions)
	}
	for r := len(successfulPivots) - 1; r >= 0; r-- {
		currVariableIndex := successfulPivots[r]
		solutions := make([]float64, numOfDimensions)
		for d := range numOfDimensions {
			var sumOfCoefficients float64 = 0
			for prev := variables - 1; prev > currVariableIndex; prev-- {
				prevSolution := results[prev][d]
				sumOfCoefficients += currMatrix[r][prev] * prevSolution
			}
			ind := variables + d
			solutions[d] = (currMatrix[r][ind] - sumOfCoefficients) / currMatrix[r][currVariableIndex]
		}
		results[currVariableIndex] = solutions
	}
	return results
}

func swapMaxRow(r int, c int, currMatrix [][]float64) bool {
	maxRowIndex := r
	maxRow := currMatrix[r][c]
	if maxRow < 0 {
		maxRow = -maxRow
	}

	for i := r; i < len(currMatrix); i++ {
		value := currMatrix[i][c]
		if value < 0 {
			value = -value
		}
		if value > maxRow {
			maxRow = value
			maxRowIndex = i
		}
	}
	if maxRow < 1e-9 {
		return false
	}
	currMatrix[r], currMatrix[maxRowIndex] = currMatrix[maxRowIndex], currMatrix[r]
	return true
}
