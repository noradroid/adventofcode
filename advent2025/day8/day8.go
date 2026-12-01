package day8

import (
	"advent2025/utils"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Run() {
	const (
		DAY         = "8"
		INPUT_URL   = "https://adventofcode.com/2025/day/" + DAY + "/input"
		SAMPLE_FILE = "day" + DAY + "/sample.txt"
		INPUT_FILE  = "day" + DAY + "/input.txt"
	)
	fmt.Printf("================= DAY %s =================\n", DAY)
	fmt.Println("   Sample:")
	content := utils.ReadInputFromFile(SAMPLE_FILE)
	input := parse(content)
	part1(input, 10)
	part2(input)
	fmt.Println("   Actual:")
	content = utils.ReadInputFromFile(INPUT_FILE)
	input = parse(content)
	part1(input, 1000)
	part2(input)
}

type Coord struct {
	X int
	Y int
	Z int
}

func parse(input string) []Coord {
	lines := strings.Split(input, "\n")
	results := make([]Coord, len(lines))

	for i := range lines {
		coordinateStrs := strings.Split(lines[i], ",")
		x, _ := strconv.Atoi(strings.TrimSpace(coordinateStrs[0]))
		y, _ := strconv.Atoi(strings.TrimSpace(coordinateStrs[1]))
		z, _ := strconv.Atoi(strings.TrimSpace(coordinateStrs[2]))
		results[i] = Coord{X: x, Y: y, Z: z}
	}

	return results
}

type Info struct {
	A    Coord
	B    Coord
	Dist int
}

func (c Coord) Equal(other Coord) bool {
	return other.X == c.X && other.Y == c.Y && other.Z == c.Z
}

func part1(input []Coord, noOfPairs int) {
	infos := []Info{}

	for i := range input {
		for j := range input {
			if j <= i {
				continue
			}

			a := input[i]
			b := input[j]
			dist := ((a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y) + (a.Z-b.Z)*(a.Z-b.Z))
			infos = append(infos, Info{A: a, B: b, Dist: dist})
		}
	}

	slices.SortStableFunc(infos, func(a Info, b Info) int {
		return a.Dist - b.Dist
	})

	connected := []Info{}

	for i := 0; i < noOfPairs; i++ {
		connected = append(connected, infos[i])
		// fmt.Printf("infos[i]: %#v\n", infos[i])
	}

	connectedGroups := []map[Coord]bool{}
	for i := range connected {
		// fmt.Printf("%d\n", len(connectedGroups))
		// fmt.Printf("item: %#v\n", connected[i])
		if i == 0 {
			group := map[Coord]bool{}
			group[connected[i].A] = true
			group[connected[i].B] = true
			connectedGroups = append(connectedGroups, group)
			continue
		}

		combineGrps := []int{}
		for j, group := range connectedGroups {
			_, okA := group[connected[i].A]
			_, okB := group[connected[i].B]
			if okA || okB {
				group[connected[i].A] = true
				group[connected[i].B] = true
				combineGrps = append(combineGrps, j)
				if len(combineGrps) == 2 {
					break
				}
			}
		}

		if len(combineGrps) == 0 {
			group := map[Coord]bool{}
			group[connected[i].A] = true
			group[connected[i].B] = true
			connectedGroups = append(connectedGroups, group)
			continue
		}

		if len(combineGrps) == 2 {
			newGrp := connectedGroups[combineGrps[0]]
			for coord := range connectedGroups[combineGrps[1]] {
				newGrp[coord] = true
			}
			connectedGroups[combineGrps[0]] = newGrp
			connectedGroups = append(connectedGroups[:combineGrps[1]], connectedGroups[combineGrps[1]+1:]...)
		}
	}

	slices.SortStableFunc(connectedGroups, func(a map[Coord]bool, b map[Coord]bool) int {
		return len(b) - len(a)
	})

	mult := len(connectedGroups[0])
	if len(connectedGroups) > 1 {
		mult *= len(connectedGroups[1])
	}
	if len(connectedGroups) > 2 {
		mult *= len(connectedGroups[2])
	}

	fmt.Printf("result:\n%d\n", mult)
}

func part2(input []Coord) {
	infos := []Info{}

	for i := range input {
		for j := range input {
			if j <= i {
				continue
			}

			a := input[i]
			b := input[j]
			dist := ((a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y) + (a.Z-b.Z)*(a.Z-b.Z))
			infos = append(infos, Info{A: a, B: b, Dist: dist})
		}
	}

	slices.SortStableFunc(infos, func(a Info, b Info) int {
		return a.Dist - b.Dist
	})

	connectedGroups := []map[Coord]bool{}
	lastConnection := Info{}
	for i := range infos {
		// fmt.Printf("%d, %d\n", len(connectedGroups), len(input))
		if len(connectedGroups) == 1 && len(connectedGroups[0]) == len(input) {
			lastConnection = infos[i-1]
			break
		}
		// fmt.Printf("item: %#v\n", infos[i])
		if i == 0 {
			group := map[Coord]bool{}
			group[infos[i].A] = true
			group[infos[i].B] = true
			connectedGroups = append(connectedGroups, group)
			continue
		}

		combineGrps := []int{}
		for j, group := range connectedGroups {
			_, okA := group[infos[i].A]
			_, okB := group[infos[i].B]
			if okA || okB {
				group[infos[i].A] = true
				group[infos[i].B] = true
				combineGrps = append(combineGrps, j)
				if len(combineGrps) == 2 {
					break
				}
			}
		}

		if len(combineGrps) == 0 {
			group := map[Coord]bool{}
			group[infos[i].A] = true
			group[infos[i].B] = true
			connectedGroups = append(connectedGroups, group)
			continue
		}

		if len(combineGrps) == 2 {
			newGrp := connectedGroups[combineGrps[0]]
			for coord := range connectedGroups[combineGrps[1]] {
				newGrp[coord] = true
			}
			connectedGroups[combineGrps[0]] = newGrp
			connectedGroups = append(connectedGroups[:combineGrps[1]], connectedGroups[combineGrps[1]+1:]...)
		}
	}

	slices.SortStableFunc(connectedGroups, func(a map[Coord]bool, b map[Coord]bool) int {
		return len(b) - len(a)
	})

	fmt.Printf("result:\n%d\n", lastConnection.A.X*lastConnection.B.X)
}
