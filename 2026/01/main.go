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

func Parse(input string) map[int]int {
	trimmedInput := strings.TrimSpace(input)
	lines := strings.Split(trimmedInput, "\n")
	nums := make(map[int]int, 0)
	for _, line := range lines {
		num, _ := strconv.Atoi(line)
		nums[num]++
	}
	return nums
}

func Part1(input string) int {
	nums := Parse(input)
	max1num := 0
	max1quantity := 0
	max2num := 0
	max2quantity := 0
	max3num := 0
	max3quantity := 0
	for num, quantity := range nums {
		if quantity > max1quantity {
			max3num = max2num
			max3quantity = max2quantity
			max2num = max1num
			max2quantity = max1quantity
			max1num = num
			max1quantity = quantity
		} else if quantity > max2quantity {
			max3num = max2num
			max3quantity = max2quantity
			max2num = num
			max2quantity = quantity
		} else if quantity > max3quantity {
			max3num = num
			max3quantity = quantity
		}
	}
	return max1num * max2num * max3num
}

func Part2(input string) int {
	nums := Parse(input)
	min1num := 0
	min1quantity := math.MaxInt
	min2num := 0
	min2quantity := math.MaxInt
	min3num := 0
	min3quantity := math.MaxInt
	for num, quantity := range nums {
		if quantity < min1quantity {
			min3num = min2num
			min3quantity = min2quantity
			min2num = min1num
			min2quantity = min1quantity
			min1num = num
			min1quantity = quantity
		} else if quantity < min2quantity {
			min3num = min2num
			min3quantity = min2quantity
			min2num = num
			min2quantity = quantity
		} else if quantity < min3quantity {
			min3num = num
			min3quantity = quantity
		}
	}

	return min1num * min2num * min3num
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
