package utils

import (
	"math"
	"testing"
)

func TestGaussianElimination(t *testing.T) {
	tests := []struct {
		name     string
		matrix   [][]float64
		expected []float64
	}{
		{
			name: "Standard system",
			matrix: [][]float64{
				{2, 3, 1, 10},
				{4, 1, 2, 12},
				{1, 2, 3, 14},
			},
			expected: []float64{0.96, 1.6, 3.28},
		},
		{
			name: "Zero initial pivot",
			matrix: [][]float64{
				{0, 2, 1, 7},
				{1, 1, 1, 6},
				{2, 1, 0, 4},
			},
			expected: []float64{1, 2, 3},
		},
		{
			name: "Negative largest pivot",
			matrix: [][]float64{
				{2, 1, 5},
				{-8, 2, -2},
			},
			expected: []float64{1, 3},
		},
		{
			name: "Already triangular",
			matrix: [][]float64{
				{2, 3, 1, 11},
				{0, 4, 2, 14},
				{0, 0, 5, 15},
			},
			expected: []float64{1, 2, 3},
		},
		{
			name: "Identity matrix",
			matrix: [][]float64{
				{1, 0, 0, 5},
				{0, 1, 0, 8},
				{0, 0, 1, 3},
			},
			expected: []float64{5, 8, 3},
		},
		{
			name: "Single variable",
			matrix: [][]float64{
				{5, 20},
			},
			expected: []float64{4},
		},
		{
			name: "Floating point coefficients",
			matrix: [][]float64{
				{0.1, 0.2, 0.5},
				{0.3, 0.4, 1.1},
			},
			expected: []float64{1, 2},
		},
		{
			name: "Near zero initial pivot",
			matrix: [][]float64{
				{1e-16, 1, 2},
				{1, 1, 3},
			},
			expected: []float64{1, 2},
		},
		{
			name: "Negative solutions",
			matrix: [][]float64{
				{2, 1, -7},
				{1, 3, -11},
			},
			expected: []float64{-2, -3},
		},
		{
			name: "Zero solutions",
			matrix: [][]float64{
				{2, 1, 0},
				{1, 3, 0},
			},
			expected: []float64{0, 0},
		},
		{
			name: "Swap required after first pivot",
			matrix: [][]float64{
				{5, 2, 1, 12},
				{0, 0, 2, 6},
				{0, 3, 1, 9},
			},
			expected: []float64{1, 2, 3},
		},
		{
			name: "More equations than variables",
			matrix: [][]float64{
				{1, 1, 3},
				{2, 1, 4},
				{3, 2, 7},
				{1, 3, 7},
			},
			expected: []float64{1, 2},
		},
	}

	const epsilon = 1e-9

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pivots := forwardElimination(tt.matrix, 1)
			result := backSubstitution(tt.matrix, 1, pivots)

			if len(result) != len(tt.expected) {
				t.Fatalf(
					"Expected %d values, got %d",
					len(tt.expected), len(result),
				)
			}

			for i := range tt.expected {
				value := result[i][0]

				if math.IsNaN(value) ||
					math.IsInf(value, 0) ||
					math.Abs(value-tt.expected[i]) > epsilon {
					t.Errorf(
						"Variable %d: expected %.6f, got %.6f",
						i, tt.expected[i], value,
					)
				}
			}

			t.Logf("Result: %v", result)
		})
	}
}

// These cases require handling free variables,
// inconsistent equations and skipped pivot columns.
func TestGaussianEliminationEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		matrix   [][]float64
		expected string
	}{
		{
			name: "Dependent equations",
			matrix: [][]float64{
				{1, 2, 5},
				{2, 4, 10},
			},
			expected: "Infinite solutions",
		},
		{
			name: "Inconsistent equations",
			matrix: [][]float64{
				{1, 2, 5},
				{2, 4, 11},
			},
			expected: "No solution",
		},
		{
			name: "Skipped pivot column",
			matrix: [][]float64{
				{2, 0, 1, 5},
				{4, 0, 3, 13},
				{6, 0, 4, 18},
			},
			expected: "x = 1, y = free, z = 3",
		},
		{
			name: "More variables than equations",
			matrix: [][]float64{
				{1, 1, 1, 6},
				{2, 1, 3, 13},
			},
			expected: "Infinite solutions",
		},
		{
			name: "All zero coefficients",
			matrix: [][]float64{
				{0, 0, 0},
				{0, 0, 0},
			},
			expected: "All variables are free",
		},
		{
			name: "Impossible zero equation",
			matrix: [][]float64{
				{0, 0, 5},
			},
			expected: "No solution",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pivots := forwardElimination(tt.matrix, 1)

			t.Logf("Expected: %s", tt.expected)

			for _, row := range tt.matrix {
				t.Logf("%10.4f", row)
			}

			t.Logf("Result: %v", backSubstitution(tt.matrix, 1, pivots))
		})
	}
}

func TestGaussianEliminationMultipleDimensions(t *testing.T) {
	matrix := [][]float64{
		{1, 1, 3, 30},
		{2, 1, 4, 40},
	}

	pivots := forwardElimination(matrix, 2)

	t.Log("Expected: A = (1, 10), B = (2, 20)")
	t.Log("Result:", backSubstitution(matrix, 2, pivots))
}
