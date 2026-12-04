package day3

import (
	"advent2026/utils"
	"fmt"
)

func Run() {
	utils.RunTemplate(
		3,
		utils.ParseToRune2D,
		part1,
		"input.txt",
		"sample.txt",
		"sample1.txt",
		"sample2.txt",
		"sample3.txt",
	)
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
