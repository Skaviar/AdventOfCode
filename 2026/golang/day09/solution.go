package day09

import (
	"aoc-2026/utils"
	"fmt"
	"slices"
)

const (
	Up = iota
	Down
	Left
	Right
)

type trace struct {
	node string
	pf   int
}

type direction struct {
	dr, dc   int
	port     int
	opposite int
}

var grid [][]trace
var queue []utils.Point
var rows, cols int
var remainingOptions []utils.Point
var totalTraces int

var directions = []direction{
	{-1, 0, Up, Down},
	{1, 0, Down, Up},
	{0, -1, Left, Right},
	{0, 1, Right, Left},
}

var ports = map[string][]int{
	"|": {Up, Down},
	"-": {Left, Right},
	"F": {Down, Right},
	"7": {Down, Left},
	"L": {Up, Right},
	"J": {Up, Left},
}

var printTimes = map[string]int{
	"|": 2,
	"-": 3,
	"F": 5,
	"7": 7,
	"L": 11,
	"J": 13,
}

func printGrid() {
	fmt.Println()

	for r := range grid {
		for c := range grid[r] {
			fmt.Print(grid[r][c].node)
		}
		fmt.Println()
	}

	fmt.Println()
}

func isValid(r, c int) bool {
	return r >= 0 && c >= 0 && r < rows && c < cols
}

func initializeGrid(inputs []string) {
	rows, cols = len(inputs), len(inputs[0])
	grid = make([][]trace, rows)
	queue = make([]utils.Point, 0)
	remainingOptions = make([]utils.Point, 0)
	totalTraces = 0

	for r, input := range inputs {
		grid[r] = make([]trace, cols)

		for c, t := range input {
			grid[r][c] = trace{
				node: string(t),
				pf:   1 + r + 1000*c,
			}

			if t != '#' {
				totalTraces++
			}

			if t == '.' {
				queue = append(queue, utils.Point{r, c})
			}
		}
	}
}

func getShape(a, b int) string {
	for shape, p := range ports {
		if slices.Contains(p, a) && slices.Contains(p, b) {
			return shape
		}
	}

	return "."
}

func getPossibleShapes(r, c int) []string {
	validPorts := make([]int, 0)
	required := make([]int, 0)

	for _, d := range directions {
		x, y := r+d.dr, c+d.dc

		if !isValid(x, y) {
			continue
		}

		node := grid[x][y].node

		switch {
		case node == ".":
			validPorts = append(validPorts, d.port)

		case slices.Contains(ports[node], d.opposite):
			validPorts = append(validPorts, d.port)
			required = append(required, d.port)
		}
	}

	possibleShapes := make([]string, 0)

	for i, m := range validPorts {
		for _, n := range validPorts[i+1:] {
			shape := getShape(m, n)
			valid := true

			for _, p := range required {
				if !slices.Contains(ports[shape], p) {
					valid = false
					break
				}
			}

			if valid && shape != "." {
				possibleShapes = append(possibleShapes, shape)
			}
		}
	}

	return possibleShapes
}

func placeTrace(r, c int, shape string, history *[]utils.Point) {
	*history = append(*history, utils.Point{r, c})
	grid[r][c].node = shape

	for _, d := range directions {
		x, y := r+d.dr, c+d.dc

		if isValid(x, y) && grid[x][y].node == "." {
			queue = append(queue, utils.Point{x, y})
		}
	}
}

func bfs(history *[]utils.Point) bool {
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		r, c := curr[0], curr[1]

		if grid[r][c].node != "." {
			continue
		}

		shapes := getPossibleShapes(r, c)

		// Contradiction.
		if len(shapes) == 0 {
			return false
		}

		// Cannot determine the shape yet.
		if len(shapes) > 1 {
			continue
		}

		placeTrace(r, c, shapes[0], history)
	}

	return true
}

func calculatePrintTime() int {
	total := 0

	for r := range grid {
		for c := range grid[r] {
			t := grid[r][c]
			total += printTimes[t.node] * t.pf
		}
	}

	return total
}

func checkRemainingOptions() {
	remainingOptions = make([]utils.Point, 0)

	for r := range rows {
		for c := range cols {
			if grid[r][c].node == "." {
				remainingOptions = append(
					remainingOptions,
					utils.Point{r, c},
				)
			}
		}
	}
}

func findNextAvailable() (utils.Point, bool) {
	for _, p := range remainingOptions {
		if grid[p[0]][p[1]].node == "." {
			return p, true
		}
	}

	return utils.Point{}, false
}

func rollback(history *[]utils.Point, checkpoint int) {
	for _, p := range (*history)[checkpoint:] {
		grid[p[0]][p[1]].node = "."
	}

	*history = (*history)[:checkpoint]
	queue = nil
}

// Detect closed circuits that do not cover the entire grid.
// Also reject invalid connections between resolved traces.
func hasPrematureCircuit() bool {
	visited := make(map[utils.Point]bool)

	for r := range rows {
		for c := range cols {
			start := utils.Point{r, c}
			node := grid[r][c].node

			if node == "." || node == "#" || visited[start] {
				continue
			}

			pending := []utils.Point{start}
			visited[start] = true

			count := 0
			closed := true

			// Traverse the connected component.
			for len(pending) > 0 {
				p := pending[0]
				pending = pending[1:]

				count++

				node := grid[p[0]][p[1]].node

				for _, port := range ports[node] {
					d := directions[port]
					x, y := p[0]+d.dr, p[1]+d.dc

					if !isValid(x, y) {
						return true
					}

					neighbor := grid[x][y].node

					// The component is still open.
					if neighbor == "." {
						closed = false
						continue
					}

					// Neighbor must connect back.
					if !slices.Contains(ports[neighbor], d.opposite) {
						return true
					}

					next := utils.Point{x, y}

					if !visited[next] {
						visited[next] = true
						pending = append(pending, next)
					}
				}
			}

			// A closed component must cover every trace.
			if closed && count < totalTraces {
				return true
			}
		}
	}

	return false
}

func nextAvailable(history *[]utils.Point) bool {
	// Reject prematurely closed circuits.
	if hasPrematureCircuit() {
		return false
	}

	p, ok := findNextAvailable()

	// Every trace is resolved and no premature circuit exists.
	if !ok {
		return true
	}

	r, c := p[0], p[1]
	possibles := getPossibleShapes(r, c)
	checkpoint := len(*history)

	for _, shape := range possibles {
		placeTrace(r, c, shape, history)

		if bfs(history) && nextAvailable(history) {
			return true
		}

		rollback(history, checkpoint)
	}

	return false
}

func Part1(inputs []string) any {
	initializeGrid(inputs)
	history := make([]utils.Point, 0)

	if !bfs(&history) {
		return "Invalid initial grid"
	}

	printGrid()

	return calculatePrintTime()
}

func Part2(inputs []string) any {
	initializeGrid(inputs)
	history := make([]utils.Point, 0)

	if !bfs(&history) {
		return "Invalid initial grid"
	}

	checkRemainingOptions()

	if nextAvailable(&history) {
		printGrid()
		return calculatePrintTime()
	}

	return "It didn't work bub"
}
