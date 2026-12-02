package day2

import (
	"advent2026/utils"
	"cmp"
	"fmt"
	"slices"
	"strings"
)

func Run() {
	const (
		DAY          = "2"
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
	input := parse(content)
	part2(input)
	content = utils.ReadInputFromFile(SAMPLE_FILE1)
	input = parse(content)
	part2(input)
	content = utils.ReadInputFromFile(SAMPLE_FILE2)
	input = parse(content)
	part2(input)
	content = utils.ReadInputFromFile(SAMPLE_FILE3)
	input = parse(content)
	part2(input)
	fmt.Println("   Actual:")
	content = utils.ReadInputFromFile(INPUT_FILE)
	input = parse(content)
	part2(input)
}

func parse(input string) []string {
	runes := strings.Split(input, "")

	return runes
}

func part1(input []string) {
	points := []string{"r", "o", "y", "g", "b", "v"}
	distance := 0
	j := 1
	for i := range input {
		currDist := 1
		for {
			if input[i] == points[j] {
				distance += currDist
				break
			} else {
				currDist += 1
				j += 1
				j %= 6
			}
		}
		j += 1
		j %= 6
	}
	fmt.Printf("distance:\n%d\n", distance)
}

func part2(input []string) {
	points := []string{"r", "o", "y", "g", "b", "v"}
	order := map[string]int{
		"r": 1,
		"v": 2,
		"b": 3,
		"g": 4,
		"y": 5,
		"o": 6,
	}
	slices.SortFunc(input[:], func(a, b string) int {
		return cmp.Compare(order[a], order[b])
	})
	distance := 0
	j := 1
	for i := range input {
		currDist := 1
		for {
			if input[i] == points[j] {
				distance += currDist
				break
			} else {
				currDist += 1
				j += 1
				j %= 6
			}
		}
		j += 1
		j %= 6
	}
	fmt.Printf("distance:\n%d\n", distance)
}
