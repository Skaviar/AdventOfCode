# Advent of Code in Go

Each day has its solution and input together:

```text
main.go
runner.go
go.mod
day01/
  solution.go
  input.txt
day02/
  solution.go
  input.txt
...
day12/
  solution.go
  input.txt
```

Edit `dayXX/input.txt` and implement `Part1` and `Part2` in that same
folder's `solution.go`. All 12 days are already registered.

Run from the `golang` directory:

```sh
go run . -day 1
go run . -day 12
```

Use `go run .` so Go includes both `main.go` and `runner.go`.
The runner reads the selected day's input, times each part, and prints answers.
Solution functions accept `[]string` and return `any` (for integer or string
answers). The placeholders return `"not implemented"` until replaced.

Input is split into lines, preserving internal blank lines and whitespace.
One final newline is removed. Both parts receive the same lines slice.

Check all packages with `go test ./...`.
