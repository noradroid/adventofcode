package day1

import (
	"advent2026/utils"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Run() {
	const (
		DAY         = "1"
		INPUT_URL   = "https://adventofcode.com/2026/day/" + DAY + "/input"
		SAMPLE_FILE = "day" + DAY + "/sample.txt"
		INPUT_FILE  = "day" + DAY + "/input.txt"
	)
	fmt.Printf("================= DAY %s =================\n", DAY)
	fmt.Println("   Sample:")
	content := utils.ReadInputFromFile(SAMPLE_FILE)
	input := parse(content)
	answer(input)
	// part2(input)
	fmt.Println("   Actual:")
	content = utils.ReadInputFromFile(INPUT_FILE)
	input = parse(content)
	answer(input)
	// part2(input)
}

func parse(input string) []int {
	inputStrings := strings.Split(input, "\n")
	inputInts := make([]int, len(inputStrings))
	for i, v := range inputStrings {
		inputInts[i], _ = strconv.Atoi(strings.TrimSpace(v))
	}
	return inputInts
}

func answer(input []int) {
	sorter := func(order []int, orderCounts []int, v int, c int) ([]int, []int) {
		if len(orderCounts) == 0 {
			orderCounts = append(orderCounts, c)
			order = append(order, v)
			return order, orderCounts
		}

		for i := range orderCounts {
			j := len(orderCounts) - i - 1
			if orderCounts[j] >= c && j == len(orderCounts)-1 {
				orderCounts = append(orderCounts, c)
				order = append(order, v)
				return order, orderCounts
			} else if orderCounts[j] >= c {
				orderCounts = slices.Insert(orderCounts, j+1, c)
				order = slices.Insert(order, j+1, v)
				return order, orderCounts
			} else if orderCounts[j] < c {
				if j == 0 {
					orderCounts = append([]int{c}, orderCounts...)
					order = append([]int{v}, order...)
					return order, orderCounts
				}
				continue
			}
		}
		return order, orderCounts
	}
	counts := make(map[int]int)
	for _, v := range input {
		counts[v] += 1
	}
	// fmt.Printf("%s\n", counts)
	order := []int{}
	orderCounts := []int{}
	for v, c := range counts {
		order, orderCounts = sorter(order, orderCounts, v, c)
		// fmt.Printf("%d | %d\n", v, c)
	}
	fmt.Printf("%d | %d | %d \n", order[0], order[1], order[2])
	fmt.Printf("%d | %d | %d \n", orderCounts[0], orderCounts[1], orderCounts[2])
	fmt.Printf("highest:\n%d\n", order[0]*order[1]*order[2])
	last := len(order) - 1
	fmt.Printf("%d | %d | %d \n", order[last-0], order[last-1], order[last-2])
	fmt.Printf("%d | %d | %d \n", orderCounts[last-0], orderCounts[last-1], orderCounts[last-2])
	fmt.Printf("lowest:\n%d\n", order[last-0]*order[last-1]*order[last-2])
}
