package day3

import (
	"advent2026/utils"
	"fmt"
)

func Run() {
	const (
		DAY          = "3"
		INPUT_URL    = "https://adventofcode.com/2026/day/" + DAY + "/input"
		SAMPLE_FILE  = "day" + DAY + "/sample.txt"
		SAMPLE_FILE1 = "day" + DAY + "/sample1.txt"
		SAMPLE_FILE2 = "day" + DAY + "/sample2.txt"
		SAMPLE_FILE3 = "day" + DAY + "/sample3.txt"
		INPUT_FILE   = "day" + DAY + "/input.txt"
	)
	fmt.Printf("================= DAY %s =================\n", DAY)
	fmt.Println("   Sample:")
	content := utils.ReadInputFromFile(SAMPLE_FILE)
	input := utils.ParseToRune2D(content)
	part1(input)
	content = utils.ReadInputFromFile(SAMPLE_FILE1)
	input = utils.ParseToRune2D(content)
	part1(input)
	content = utils.ReadInputFromFile(SAMPLE_FILE2)
	input = utils.ParseToRune2D(content)
	part1(input)
	content = utils.ReadInputFromFile(SAMPLE_FILE3)
	input = utils.ParseToRune2D(content)
	part1(input)
	fmt.Println("   Actual:")
	content = utils.ReadInputFromFile(INPUT_FILE)
	input = utils.ParseToRune2D(content)
	part1(input)
}

type Coords struct {
	x int
	y int
}

func part1(input [][]rune) {
	getAllCorners := func(input [][]rune) []Coords {
		corners := []Coords{}
		for i := range len(input) {
			for j := range len(input[i]) {
				if input[i][j] == '#' {
					corners = append(corners, Coords{x: i, y: j})
				}
			}
		}
		return corners
	}
	checkOtherCorners := func(input [][]rune, corner Coords, displacement int) bool {
		x := []int{1, 1, 0}
		y := []int{0, 1, 1}
		for i := range x {
			newX := corner.x + x[i]*displacement
			newY := corner.y + y[i]*displacement
			if newX > len(input) || newY > len(input[corner.x]) {
				return false
			}
			if input[newX][newY] != '#' {
				return false
			}
		}
		return true
	}
	countSquaresForCorner := func(input [][]rune, corner Coords) int {
		count := 0
		distToSideX := len(input) - corner.x - 1
		distToSideY := len(input[corner.x]) - corner.y - 1
		minDist := min(distToSideX, distToSideY)
		for i := 1; i <= minDist; i++ {
			if checkOtherCorners(input, corner, i) {
				count += 1
			}
		}
		return count
	}
	corners := getAllCorners(input)
	count := 0
	for _, c := range corners {
		count += countSquaresForCorner(input, c)
	}

	fmt.Printf("count:\n%d\n", count)
}
