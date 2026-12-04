package utils

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func ReadInputFromFile(fileName string) string {
	content, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatalf("error reading from file %s: %v\n", fileName, err)
	}
	cont := string(content)

	return cont
}

func RunTemplate[T any](
	DAY int,
	parser func(string) T,
	solver func(T),
	inputFileName string,
	sampleFileNames ...string,
) {
	_ = "https://adventofcode.com/2026/day/" + strconv.Itoa(DAY) + "/input"
	files := []string{}
	for _, name := range sampleFileNames {
		files = append(files, "day"+strconv.Itoa(DAY)+"/"+name)
	}
	INPUT_FILE := "day" + strconv.Itoa(DAY) + "/" + inputFileName
	fmt.Printf("================= DAY %d =================\n", DAY)
	fmt.Println("   Sample:")
	for _, file := range files {
		content := ReadInputFromFile(file)
		input := parser(content)
		solver(input)
	}
	fmt.Println("   Actual:")
	content := ReadInputFromFile(INPUT_FILE)
	input := parser(content)
	solver(input)
}

func ParseToRune2D(input string) [][]rune {
	lines := strings.Split(input, "\n")
	for i := range len(lines) {
		lines[i] = strings.TrimSpace(lines[i])
	}

	i := 0
	for i < len(lines) {
		if lines[i] == "" {
			lines = append(lines[:i], lines[i+1:]...)
		} else {
			i++
		}
	}

	runes := [][]rune{}
	for _, line := range lines {
		runes = append(runes, []rune(line))
	}

	return runes
}
