package utils

import (
	"log"
	"os"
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
