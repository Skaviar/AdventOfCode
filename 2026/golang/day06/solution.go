package day06

import (
	"aoc-2026/utils"
	"log"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

var connections map[int][]int
var queue []int
var remaining map[int]struct{}
var n int

func createGraph(inputs []string) {
	connections = make(map[int][]int)
	remaining = make(map[int]struct{})
	queue = make([]int, 0)
	for _, input := range inputs {
		parsed := strings.Split(input, "-")
		start, connected := parsed[0], parsed[1]
		startInt, err := strconv.Atoi(start)
		if err != nil {
			log.Fatal("error converting startInt")
		}
		neighbours := strings.Split(connected, ",")
		for _, neighbour := range neighbours {
			endInt, err := strconv.Atoi(neighbour)
			if err != nil {
				log.Fatal("error converting endInt")
			}
			connections[startInt] = append(connections[startInt], endInt)
			connections[endInt] = append(connections[endInt], startInt)
		}
	}

	for k, v := range connections {
		if len(v) == 2 {
			queue = append(queue, k)
		} else {
			remaining[k] = struct{}{}
		}
	}
	n = len(connections)
}

func bfs() {
	if len(remaining) == 1 {
		return
	}

	for len(queue) != 0 && len(remaining) > 1 {
		curr := queue[0]
		queue = queue[1:]
		for _, x := range connections[curr] {
			if _, ok := remaining[x]; !ok {
				continue
			}
			queue = append(queue, x)
			delete(remaining, x)
		}
	}

}

func Part1(input []string) any {
	createGraph(input)
	// fmt.Println("queue -> ", queue)
	// fmt.Println("connections -> ", connections)
	// fmt.Println("remaining before processing -> ", remaining)
	bfs()
	// fmt.Println("remaining after processing -> ", remaining)
	return slices.Collect(maps.Keys(remaining))[0]
}

func calculateDistances(corner int) map[int]int {
	distances := map[int]int{corner: 0}
	queue := []int{corner}
	d := 0
	for len(queue) != 0 {
		n = len(queue)
		for i := 0; i < n; i++ {
			curr := queue[0]
			queue = queue[1:]
			for _, c := range connections[curr] {
				if _, ok := distances[c]; ok {
					continue
				}
				queue = append(queue, c)
				distances[c] = distances[curr] + 1
			}
		}
		d += 1
	}
	return distances

}

func adjacentCorner(corners []int, curr int, distances map[int]int) int {
	res := -1

	for _, c := range corners {
		if c != curr && (res == -1 || distances[c] < distances[res]) {
			res = c
		}
	}

	return res
}
func Part2(input []string) any {
	createGraph(input)
	corners := make([]int, 0)
	for k, v := range connections {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}
	firstCorner := corners[0]
	d1 := calculateDistances(firstCorner)
	secondCorner := adjacentCorner(corners, corners[0], d1)
	d2 := calculateDistances(secondCorner)
	coordinates := make(map[int]utils.Pair[int, int])

	L := d1[secondCorner]
	for p := range connections {
		x := (d1[p] - d2[p] + L) / 2
		y := (d1[p] + d2[p] - L) / 2
		coordinates[p] = utils.Pair[int, int]{First: x, Second: y}
	}

	equations := [][]float64{
		{
			float64(coordinates[1].First),
			float64(coordinates[1].Second),
			1, 47, 30,
		},
		{
			float64(coordinates[2].First),
			float64(coordinates[2].Second),
			1, 29, 59,
		},
		{
			float64(coordinates[3].First),
			float64(coordinates[3].Second),
			1, 56, 35,
		},
	}

	solver := utils.NewGaussian(equations, 2)
	results := solver.Solve()
	x := float64(coordinates[2026].First)
	y := float64(coordinates[2026].Second)

	X := results[0][0]*x +
		results[1][0]*y +
		results[2][0]

	Y := results[0][1]*x +
		results[1][1]*y +
		results[2][1]

	return []float64{math.Round(X), math.Round(Y)}
}
