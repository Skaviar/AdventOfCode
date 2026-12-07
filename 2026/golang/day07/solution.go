package day07

import (
	"aoc-2026/utils"
	"log"
	"strconv"
	"strings"
)

var inOrder map[string]int
var outOrder map[string][]child
var coordinates map[string]utils.Point
var queue []string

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
			dependentNode := child{
				node: node,
				resolver: func() utils.Point {
					p1, ok := coordinates[dependencies[0]]
					if !ok {
						log.Fatal("parent is not resolved yet", p1)
					}
					p2, ok := coordinates[dependencies[1]]
					if !ok {
						log.Fatal("parent is not resolved yet", p2)
					}
					r1 := (p1[0] + p2[0]) / 2
					r2 := (p1[1] + p2[1]) / 2
					return utils.Point{r1, r2}
				},
			}
			outOrder[dependencies[0]] = append(outOrder[dependencies[0]], dependentNode)
			outOrder[dependencies[1]] = append(outOrder[dependencies[1]], dependentNode)
			inOrder[node] += 2
		}

	}

}

func bfs() {
	for len(queue) != 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, out := range outOrder[curr] {
			inOrder[out.node] = inOrder[out.node] - 1
			if inOrder[out.node] == 0 {
				coordinates[out.node] = out.resolver()
				queue = append(queue, out.node)
			}
		}

	}
}

func Part1(input []string) any {
	buildGraph(input)
	// fmt.Println(outOrder)
	// fmt.Println(queue)
	bfs()
	return coordinates["SHOVEL"]
}

func Part2(input []string) any {
	buildGraph(input)
	// fmt.Println(outOrder)
	// fmt.Println(queue)
	bfs()
	return coordinates["X"]
}
