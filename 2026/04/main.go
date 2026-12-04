package main

import (
	_ "embed"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed input.txt
var input string

func Parse(input string) []string {
	trimmedInput := strings.TrimSpace(input)
	lines := strings.Split(trimmedInput, "\n")
	return lines
}

func Validade(line string, size int) bool {
	substr := []byte(line[0:size])

	for j := size; j < len(line); j++ {
		if substr[j%size] == '?' {
			substr[j%size] = line[j]
		} else if substr[j%size] != line[j] && line[j] != '?' {
			return false
		}
	}

	return true
}

func Part1(input string) int {
	lines := Parse(input)
	sum := 0

	for _, line := range lines {
		for size := 1; size <= len(line); size++ {
			if Validade(line, size) {
				sum += size
				break
			}
		}
	}

	return sum
}

func Part2(input string) int {
	lines := Parse(input)
	line := strings.Join(lines, "")

	for size := 1; size < len(line); size++ {
		if Validade(line, size) {
			return size
		}
	}

	return len(line)
}

func main() {
	_, file, _, _ := runtime.Caller(0)
	dayDir := filepath.Dir(file)
	fmt.Printf("%s day %s solution\n", filepath.Base(filepath.Dir(dayDir)), filepath.Base(dayDir))

	start := time.Now()
	fmt.Println("* Part1:")
	fmt.Println("\t* Result: ", Part1(input))
	fmt.Println("\t* Time: ", time.Since(start))

	start = time.Now()
	fmt.Println("* Part2:")
	fmt.Println("\t* Result: ", Part2(input))
	fmt.Println("\t* Time: ", time.Since(start))
}
