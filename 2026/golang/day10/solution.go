package day10

import (
	"aoc-2026/utils"
	"slices"
)

var queue, shelters []utils.Point
var robotsToShelter map[utils.Point]int
var distances []utils.Pair[utils.Point, int]
var rows, cols int

func solveRegion(region []string) int {
	rows, cols = len(region), len(region[0])
	queue = make([]utils.Point, 0)
	shelters = make([]utils.Point, 0)
	distances = make([]utils.Pair[utils.Point, int], 0)
	robotsToShelter = make(map[utils.Point]int, 0)

	for r := range rows {
		for c := range cols {
			if string(region[r][c]) == "S" {
				p := utils.Point{r, c}
				shelters = append(shelters, p)
			}
		}
	}
	for _, s := range shelters {
		visited := make(map[utils.Point]struct{}, 0)
		bfs(region, s, visited)
	}

	slices.SortFunc(distances, func(a, b utils.Pair[utils.Point, int]) int {
		return a.Second - b.Second
	})

	for i := range distances {
		robot, distance := distances[i].First, distances[i].Second
		if _, ok := robotsToShelter[robot]; !ok {
			robotsToShelter[robot] = distance
		}
	}
	res := 0
	for _, v := range robotsToShelter {
		res += v
	}
	return res
}

func bfs(region []string, shelter utils.Point, visited map[utils.Point]struct{}) {
	directions := [][2]int{
		{0, 1},
		{1, 0},
		{0, -1},
		{-1, 0},
	}
	dist := 1
	queue = append(queue, shelter)
	visited[shelter] = struct{}{}
	for len(queue) > 0 {
		n := len(queue)
		for range n {
			curr := queue[0]
			queue = queue[1:]

			for _, d := range directions {
				dr, dc := d[0], d[1]
				x, y := curr[0]+dr, curr[1]+dc
				if x < rows && x >= 0 && y >= 0 && y < cols {
					pointString := string(region[x][y])
					point := utils.Point{x, y}
					if _, ok := visited[point]; ok {
						continue
					}
					switch {
					case pointString == ".":
						visited[point] = struct{}{}
						queue = append(queue, point)
					case pointString == "@":
						visited[point] = struct{}{}
						distances = append(distances, utils.Pair[utils.Point, int]{
							First:  point,
							Second: dist,
						})
					default:
						continue
					}

				}
			}
		}
		dist += 1
	}

}

func Part1(input []string) any {
	// TODO: Solve part 1.
	region := make([]string, 0)
	finalResult := 1
	for _, x := range input {
		if len(x) == 0 {
			finalResult *= solveRegion(region)
			region = make([]string, 0)
			continue
		}
		region = append(region, x)
	}

	if len(region) > 0 {
		finalResult *= solveRegion(region)
	}

	return finalResult
}

func Part2(input []string) any {
	// TODO: Solve part 2.
	return "not implemented"
}
