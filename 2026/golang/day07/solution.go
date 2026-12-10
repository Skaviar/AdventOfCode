package day07

import (
	"aoc-2026/utils"
	"fmt"
	"log"
	"strconv"
	"strings"
)

var inOrder map[string]int
var outOrder map[string][]child
var coordinates map[string]utils.Point
var variables map[string]int
var queue []string
var equations [][]float64

type Order int

const (
	OrderEnum = iota
	OrderMiddle
	OrderStart
	OrderLast
)

type child struct {
	node     string
	resolver func() utils.Point
}

func buildGraph(hints []string) {
	queue = make([]string, 0)
	coordinates = make(map[string]utils.Point)
	inOrder = make(map[string]int)
	outOrder = make(map[string][]child)
	for _, hint := range hints {

		switch {
		case strings.Contains(hint, "at"):
			splitString := strings.Split(hint, "at")
			firstPart := strings.Split(splitString[0], "is")[0]
			node := strings.TrimSpace(firstPart)
			secondPart := strings.Split(strings.TrimSpace(splitString[1]), ",")
			x, _ := strconv.Atoi(secondPart[0])
			y, _ := strconv.Atoi(secondPart[1])
			coordinates[node] = utils.Point{x, y}
			inOrder[node] = 0
			queue = append(queue, node)

		case strings.Contains(hint, "from"):
			splitString := strings.Split(hint, "from")
			dependency := strings.Split(splitString[0], "is")
			firstPart := dependency[0]
			node := strings.TrimSpace(firstPart)
			parent := strings.TrimSpace(splitString[1])
			points := strings.Split(dependency[1], ",")
			x, _ := strconv.Atoi(strings.TrimSpace(points[0]))
			y, _ := strconv.Atoi(strings.TrimSpace(points[1]))
			dependentNode := child{
				node: node,
				resolver: func() utils.Point {
					p, ok := coordinates[parent]
					if !ok {
						log.Fatal("parent is not resolved yet", parent)
					}
					r1 := p[0] + x
					r2 := p[1] + y
					return utils.Point{r1, r2}
				},
			}
			outOrder[parent] = append(outOrder[parent], dependentNode)
			inOrder[node] += 1

		case strings.Contains(hint, "between"):
			splitString := strings.Split(hint, "between")
			firstPart := strings.Split(splitString[0], "is")[0]
			node := strings.TrimSpace(firstPart)
			dependencies := strings.Split(splitString[1], "and")
			dependencies[0] = strings.TrimSpace(dependencies[0])
			dependencies[1] = strings.TrimSpace(dependencies[1])
			createBetween(dependencies[0], node, dependencies[1], OrderMiddle)
		}
	}

}

func createBetween(p string, q string, r string, order Order) {
	var r1, r2 int
	dependentNode := child{
		node: q,
		resolver: func() utils.Point {
			p1, ok := coordinates[p]
			if !ok {
				log.Fatal("parent is not resolved yet", p1)
			}
			p2, ok := coordinates[r]
			if !ok {
				log.Fatal("parent is not resolved yet", p2)
			}

			switch order {
			case OrderMiddle:
				r1 = (p1[0] + p2[0]) / 2
				r2 = (p1[1] + p2[1]) / 2
			case OrderStart:
				r1 = (p2[0] - p1[0])
				r2 = (p2[1] - p1[1])
			case OrderLast:
				r1 = (p2[0] + p1[0])
				r2 = (p2[1] + p1[1])
			}
			return utils.Point{r1, r2}
		},
	}
	if _, ok := coordinates[q]; !ok {
		outOrder[p] = append(outOrder[p], dependentNode)
		outOrder[r] = append(outOrder[r], dependentNode)
		inOrder[q] += 2
	}
}

func bfs() {
	for len(queue) != 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, out := range outOrder[curr] {
			if inOrder[out.node] == 0 {
				continue
			}
			inOrder[out.node] = inOrder[out.node] - 1
			if inOrder[out.node] == 0 {
				coordinates[out.node] = out.resolver()
				queue = append(queue, out.node)
			}
		}

	}
}

func buildVariables(hints []string) {
	variables = make(map[string]int)
	count := 0
	for _, hint := range hints {

		switch {
		case strings.Contains(hint, "at"):
			splitString := strings.Split(hint, "at")
			firstPart := strings.Split(splitString[0], "is")[0]
			node := strings.TrimSpace(firstPart)
			if _, ok := variables[node]; !ok {
				variables[node] = count
				count++
			}
		case strings.Contains(hint, "from"):
			splitString := strings.Split(hint, "from")
			dependency := strings.Split(splitString[0], "is")
			firstPart := dependency[0]
			node := strings.TrimSpace(firstPart)
			if _, ok := variables[node]; !ok {
				variables[node] = count
				count++
			}
			parent := strings.TrimSpace(splitString[1])
			if _, ok := variables[parent]; !ok {
				variables[parent] = count
				count++
			}
		case strings.Contains(hint, "between"):
			splitString := strings.Split(hint, "between")
			firstPart := strings.Split(splitString[0], "is")[0]
			node := strings.TrimSpace(firstPart)
			if _, ok := variables[node]; !ok {
				variables[node] = count
				count++
			}

			dependencies := strings.Split(splitString[1], "and")
			p := strings.TrimSpace(dependencies[0])
			q := strings.TrimSpace(dependencies[1])
			if _, ok := variables[p]; !ok {
				variables[p] = count
				count++
			}
			if _, ok := variables[q]; !ok {
				variables[q] = count
				count++
			}
		}
	}
}

func buildEquations(hints []string) [][]float64 {
	nv := len(variables)
	equations = make([][]float64, 0)
	for _, hint := range hints {
		equationRow := make([]float64, len(variables)+2)
		switch {
		case strings.Contains(hint, "at"):
			splitString := strings.Split(hint, "at")
			firstPart := strings.Split(splitString[0], "is")[0]
			node := strings.TrimSpace(firstPart)
			secondPart := strings.Split(strings.TrimSpace(splitString[1]), ",")
			x, _ := strconv.Atoi(secondPart[0])
			y, _ := strconv.Atoi(secondPart[1])
			nodeIndex, _ := variables[node]
			equationRow[nodeIndex] = 1
			equationRow[nv+0] = float64(x)
			equationRow[nv+1] = float64(y)
			equations = append(equations, equationRow)

		case strings.Contains(hint, "from"):
			splitString := strings.Split(hint, "from")
			dependency := strings.Split(splitString[0], "is")
			firstPart := dependency[0]
			node := strings.TrimSpace(firstPart)
			parent := strings.TrimSpace(splitString[1])
			points := strings.Split(dependency[1], ",")
			x, _ := strconv.Atoi(strings.TrimSpace(points[0]))
			y, _ := strconv.Atoi(strings.TrimSpace(points[1]))

			nodeIndex, _ := variables[node]
			parIndex, _ := variables[parent]
			equationRow[nodeIndex] = 1
			equationRow[parIndex] = -1
			equationRow[nv+0] = float64(x)
			equationRow[nv+1] = float64(y)
			equations = append(equations, equationRow)

		case strings.Contains(hint, "between"):
			splitString := strings.Split(hint, "between")
			firstPart := strings.Split(splitString[0], "is")[0]
			node := strings.TrimSpace(firstPart)
			dependencies := strings.Split(splitString[1], "and")
			p := strings.TrimSpace(dependencies[0])
			q := strings.TrimSpace(dependencies[1])

			nodeIndex, _ := variables[node]
			pIndex, _ := variables[p]
			qIndex, _ := variables[q]
			equationRow[nodeIndex] = 2
			equationRow[pIndex] = -1
			equationRow[qIndex] = -1
			equationRow[nv+0] = 0
			equationRow[nv+1] = 0
			equations = append(equations, equationRow)
		}
	}

	for k, v := range coordinates {
		equationRow := make([]float64, len(variables)+2)
		equationRow[variables[k]] = 1
		equationRow[nv] = float64(v[0])
		equationRow[nv+1] = float64(v[1])
	}

	return equations
}

func Part1(input []string) any {
	buildGraph(input)
	// fmt.Println(outOrder)
	// fmt.Println(queue)
	bfs()
	return coordinates["SHOVEL"]
}

func Part2(input []string) any {
	// buildGraph(input)
	// bfs()

	buildVariables(input)
	buildEquations(input)
	// fmt.Println(outOrder)
	// fmt.Println(queue)
	// bfs()
	// fmt.Println(variables)
	// fmt.Println(len(equations))
	// for _, equation := range equations {
	// 	fmt.Println(equation)
	// }

	equationSolver := utils.NewGaussian(equations, 2)
	results := equationSolver.Solve()

	// for k, v := range variables {
	// 	fmt.Printf("\n%s solution for x and y is %f %f\n", k, results[v][0], results[v][1])
	// }

	fmt.Printf("SHOVEL's values are %0.1f,%0.1f \n", results[variables["SHOVEL"]][0], results[variables["SHOVEL"]][1])
	fmt.Printf("X's values are %0.1f,%0.1f \n", results[variables["X"]][0], results[variables["X"]][1])

	return nil
}
