package main

import (
	_ "embed"
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

//go:embed input.txt
var input string

func Parse(input string) ([]rune, int, int) {
	trimmedInput := strings.TrimSpace(input)
	lines := strings.Split(trimmedInput, "\n")
	seedStr := strings.TrimLeft(lines[0], "Seed: ")
	startStr := strings.TrimLeft(lines[1], "Password start: ")
	lengthStr := strings.TrimLeft(lines[2], "Password length: ")

	seed := make([]rune, 0)
	for _, c := range seedStr {
		seed = append(seed, c)
	}

	start, _ := strconv.Atoi(startStr)
	length, _ := strconv.Atoi(lengthStr)

	return seed, start, length
}

func RunAlgo(seed []rune, i int) []rune {
	begin := i
	end := i + (i + 1)
	for j := end - 1; j >= begin; j-- {
		seed = append(seed, seed[j])
	}
	return seed
}

func Part1(input string) string {
	seed, start, length := Parse(input)
	start -= 1

	for i := 0; len(seed) < start+length; i++ {
		seed = RunAlgo(seed, i)
	}

	return string(seed[start : start+length])
}

func GetM(n, l int) int {
	sqrt := math.Sqrt(float64(8*n - 8*l + 1))
	return int(math.Ceil((-1 + sqrt) / 2))
}

func GetN(M, l int) int {
	return l + M*(M+1)/2
}

func GetP(n, l int) int {
	M := GetM(n, l)
	N := GetN(M, l)
	return M + N - n
}

func Part2(input string) string {
	seed, start, length := Parse(input)

	start += 100000000000000

	solution := make([]rune, 0)

	l := len(seed)
	for i := start; i < start+length; i++ {
		P := i
		for P > l {
			P = GetP(P, l)
		}
		solution = append(solution, seed[P-1])
	}

	return string(solution)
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
