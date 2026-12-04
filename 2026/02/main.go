package main

import (
	_ "embed"
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

//go:embed input.txt
var input string

func Parse(input string) []int {
	trimmedInput := strings.TrimSpace(input)
	parsed := make([]int, 0)
	mapper := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	for _, line := range trimmedInput {
		n := mapper[line]
		parsed = append(parsed, n)
	}
	return parsed
}

func Solve(input []int) int {
	j := 0
	sum := 0
	for _, num := range input {
		for i := range 6 {
			if num == (j+i+1)%6 {
				sum += i + 1
				j = num
				break
			}
		}
	}
	return sum
}

func Part1(input string) int {
	return Solve(Parse(input))
}

func Part2(input string) int {
	nums := Parse(input)
	sort.Slice(nums, func(i, j int) bool {
		if nums[i] == 0 {
			return true
		}
		if nums[j] == 0 {
			return false
		}
		return nums[i] > nums[j]
	})
	return Solve(nums)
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
