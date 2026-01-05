package day7

import (
	"advent2025/utils"
	"fmt"
	"strings"
)

func Run() {
	const (
		DAY         = "7"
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

func parse(input string) [][]rune {
	lines := strings.Split(input, "\n")
	results := make([][]rune, len(lines))

	for i := range lines {
		for j := range lines[i] {
			results[i] = append(results[i], rune(lines[i][j]))
		}
	}

	return results
}

func part1(input [][]rune) {
	count := 0
	for i := range input {
		if i == 0 {
			continue
		}
		for j, c := range input[i] {
			// find the start location
			if i == 1 {
				if input[i-1][j] == 'S' {
					input[i][j] = '|'
				}
			} else {
				if c == '^' && input[i-1][j] == '|' {
					if j > 0 {
						input[i][j-1] = '|'
					}
					if j < len(input[i])-1 {
						input[i][j+1] = '|'
					}
					count++
				} else if input[i-1][j] == '|' {
					input[i][j] = '|'
				}
			}
		}
	}

	for i := range input {
		for j := range input[i] {
			fmt.Printf("%c", input[i][j])
		}
		fmt.Println()
	}

	fmt.Printf("result:\n%d\n", count)
}

// part2 gets the input modified by part 1
func part2(input [][]rune) {
	counts := make([][]int, len(input))
	for i := range counts {
		counts[i] = make([]int, len(input[i]))
	}

	result := 0
	for i := len(input) - 1; i >= 0; i-- {
		for j, c := range input[i] {
			if i == len(input)-1 {
				if c == '|' {
					counts[i][j] = 1
				}
			} else if i == 0 {
				if c == 'S' {
					result = counts[i+1][j]
					break
				}
			} else {
				if input[i][j] == '|' && input[i+1][j] == '^' {
					if j-1 >= 0 {
						counts[i][j] += counts[i+1][j-1]
					}
					if j+1 < len(input[i]) {
						counts[i][j] += counts[i+1][j+1]
					}
				} else if input[i][j] == '|' && input[i+1][j] == '|' {
					counts[i][j] = counts[i+1][j]
				}
			}
		}
	}

	for i := range counts {
		for j := range counts[i] {
			fmt.Printf("%d", counts[i][j])
		}
		fmt.Println()
	}

	fmt.Printf("result:\n%d\n", result)
}
