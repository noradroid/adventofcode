package day9

import (
	"advent2025/utils"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

func Run() {
	const (
		DAY         = "9"
		INPUT_URL   = "https://adventofcode.com/2025/day/" + DAY + "/input"
		SAMPLE_FILE = "day" + DAY + "/sample.txt"
		INPUT_FILE  = "day" + DAY + "/input.txt"
	)
	fmt.Printf("================= DAY %s =================\n", DAY)
	fmt.Println("   Sample:")
	content := utils.ReadInputFromFile(SAMPLE_FILE)
	input := parse(content)
	part1(input)
	part2(input)
	fmt.Println("   Actual:")
	content = utils.ReadInputFromFile(INPUT_FILE)
	input = parse(content)
	part1(input)
	part2(input)
}

type Coord struct {
	X int
	Y int
}

func parse(input string) []Coord {
	lines := strings.Split(input, "\n")
	results := make([]Coord, len(lines))

	for i := range lines {
		coordinateStrs := strings.Split(lines[i], ",")
		x, _ := strconv.Atoi(strings.TrimSpace(coordinateStrs[0]))
		y, _ := strconv.Atoi(strings.TrimSpace(coordinateStrs[1]))
		results[i] = Coord{X: x, Y: y}
	}

	return results
}

type Info struct {
	A    Coord
	B    Coord
	Area int
}

func (c Coord) Equal(other Coord) bool {
	return other.X == c.X && other.Y == c.Y
}

func (c Coord) Area(other Coord) int {
	x := math.Abs(float64((other.X - c.X))) + 1
	y := math.Abs(float64((other.Y - c.Y))) + 1
	result := x * y
	return int(result)
}

func part1(input []Coord) {
	largestArea := 0

	for i := range input {
		for j := range input {
			if j <= i {
				continue
			}

			a := input[i]
			b := input[j]
			area := a.Area(b)
			if area > largestArea {
				largestArea = area
			}
		}
	}

	fmt.Printf("result:\n%d\n", largestArea)
}

func getGridSize(coords []Coord) (minX int, minY int, maxX int, maxY int) {
	minX = math.MaxInt32
	minY = math.MaxInt32
	maxX = 0
	maxY = 0
	for _, c := range coords {
		if c.X > maxX {
			maxX = c.X
		}
		if c.X < minX {
			minX = c.X
		}
		if c.Y > maxY {
			maxY = c.Y
		}
		if c.Y < minY {
			minY = c.Y
		}
	}
	maxX += 1
	maxY += 1
	return
}

func part2(input []Coord) {
	minX, minY, gridX, gridY := getGridSize(input)
	grid := [][]rune{}
	for i := minY; i < gridY; i++ {
		row := []rune{}
		for j := minX; j < gridX; j++ {
			row = append(row, '.')
		}
		grid = append(grid, row)
	}

	// print grid
	for _, row := range grid {
		fmt.Println(string(row))
	}
	fmt.Println()

	prev := input[len(input)-1]
	for _, c := range input {
		grid[c.Y-minY][c.X-minX] = '#'
		if c.X == prev.X {
			startY := min(c.Y, prev.Y)
			endY := max(c.Y, prev.Y)
			for j := startY + 1; j < endY; j++ {
				grid[j-minY][c.X-minX] = 'X'
			}
		} else if c.Y == prev.Y {
			startX := min(c.X, prev.X)
			endX := max(c.X, prev.X)
			for j := startX + 1; j < endX; j++ {
				grid[c.Y-minY][j-minX] = 'X'
			}
		}
		prev = c
	}

	// print grid
	// for _, row := range grid {
	// 	fmt.Println(string(row))
	// }
	// fmt.Println()

	// need to 'colour' in the inside of the shapes
	startRow := -1
	for i, row := range grid {
		startCol := -1
		for j, c := range row {
			if c == 'X' || c == '#' {
				if startCol == -1 {
					startCol = j
					continue
				} else {
					if startRow != i {
						startCol = -1
					}
				}
				if startRow == -1 || startRow == i {
					startRow = i
				} else {
					startRow = -1
				}
			}
			if c == '.' {
				if startCol != -1 && startRow != -1 {
					// fmt.Printf("startRow: %d, startCol: %d, i: %d, j: %d\n", startRow, startCol, i, j)
					grid[i][j] = 'X'
				}
			}
		}
	}

	// print grid
	// for _, row := range grid {
	// 	fmt.Println(string(row))
	// }

	infos := []Info{}

	for i := range input {
		for j := range input {
			if j <= i {
				continue
			}

			a := input[i]
			b := input[j]
			infos = append(infos, Info{A: a, B: b, Area: a.Area(b)})
		}
	}

	slices.SortStableFunc(infos, func(a Info, b Info) int {
		return b.Area - a.Area
	})

	largestArea := 0
	for _, option := range infos {
		smallX := min(option.A.X, option.B.X)
		bigX := max(option.A.X, option.B.X)
		smallY := min(option.A.Y, option.B.Y)
		bigY := max(option.A.Y, option.B.Y)
		fmt.Printf("option X: %d-%d, Y: %d-%d\n", smallX, bigX, smallY, bigY)
		invalid := false
		for i := smallY - minY; i <= bigY-minY; i++ {
			for j := smallX - minX; j <= bigX-minX; j++ {
				if grid[i][j] != 'X' && grid[i][j] != '#' {
					invalid = true
					break
				}
			}
			if invalid {
				break
			}
		}
		if !invalid {
			largestArea = option.Area
			break
		}
	}

	fmt.Printf("result:\n%d\n", largestArea)
}
