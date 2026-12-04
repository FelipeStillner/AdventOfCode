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

func Parse(input string) [][]int {
	trimmedInput := strings.TrimSpace(input)
	lines := strings.Split(trimmedInput, "\n")
	parsed := make([][]int, 0)
	for _, line := range lines {
		parsed_line := make([]int, 0)
		for i := range line {
			if line[i] == '#' {
				parsed_line = append(parsed_line, 1)
			} else {
				parsed_line = append(parsed_line, 0)
			}
		}
		parsed = append(parsed, parsed_line)
	}
	return parsed
}

func Part1(input string) int {
	parsed := Parse(input)
	sum := 0

	mi := len(parsed)
	mj := len(parsed[0])

	for i := range parsed {
		for j := range parsed[i] {
			for s := 1; (s+i < mi) && (s+j < mj); s++ {
				p1 := parsed[i][j] == 1
				p2 := parsed[i+s][j] == 1
				p3 := parsed[i][j+s] == 1
				p4 := parsed[i+s][j+s] == 1
				if p1 && p2 && p3 && p4 {
					sum++
				}
			}
		}
	}
	return sum
}

func Part2(input string) int {
	parsed := Parse(input)
	sum := 0

	mi := len(parsed)
	mj := len(parsed[0])

	for i := range parsed {
		for j := range parsed[i] {
			for s1 := 0; (s1+i < mi) && (j-s1 >= 0); s1++ {
				for s2 := 1; (s2+j < mj) && (i+s1+s2 < mi); s2++ {
					p1 := parsed[i][j] == 1
					p2 := parsed[i+s1][j+s2] == 1
					p3 := parsed[i+s2][j-s1] == 1
					p4 := parsed[i+s1+s2][j+s2-s1] == 1
					if p1 && p2 && p3 && p4 {
						sum++
					}
				}
			}
		}
	}
	return sum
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
