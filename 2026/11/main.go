package main

import (
	_ "embed"
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed input.txt
var input string

func Part1(input string) int {
	trimmedInput := strings.TrimSpace(input)
	lines := strings.Split(trimmedInput, "\n")

	acc := 2026

	for _, line := range lines {
		trimmedLine, _ := strings.CutPrefix(line, "acc = ")
		b, a, found := strings.Cut(trimmedLine, " if ")

		var tmp int
		a2, found2 := strings.CutPrefix(b, "acc + ")
		if found2 {
			n, _ := strconv.Atoi(a2)
			tmp = acc + n
		} else {
			b2, _ := strings.CutSuffix(b, " - acc")
			n, _ := strconv.Atoi(b2)
			tmp = n - acc
		}

		if found {
			n, _ := strconv.Atoi(a[6:])
			cont := strings.Contains(a, ">")
			if cont {
				if acc > n {
					acc = tmp
				}
			} else {
				if acc < n {
					acc = tmp
				}
			}
		} else {
			acc = tmp
		}
	}

	return acc
}

type Range [2]int

func MergeRanges(ranges []Range) []Range {
	ranges = slices.DeleteFunc(ranges, func(r Range) bool { return r[0] >= r[1] })
	if len(ranges) == 0 {
		return ranges
	}

	sort.Slice(ranges, func(i, j int) bool { return ranges[i][0] < ranges[j][0] })

	merged := []Range{ranges[0]}
	for i := 1; i < len(ranges); i++ {
		r := ranges[i]
		lastId := len(merged) - 1
		last := merged[lastId]
		if r[0] <= last[1] {
			merged[lastId][1] = max(last[1], r[1])
		} else {
			merged = append(merged, r)
		}
	}

	return merged
}

func FilterRange(r1 Range, floor, ceil int) Range {
	l := max(r1[0], floor)
	h := min(r1[1], ceil)
	if l >= h {
		return Range{}
	}
	return Range{l, h}
}

func UpdateRanges(line string, ranges []Range) []Range {
	newRanges := []Range{}

	trimmedLine, _ := strings.CutPrefix(line, "acc = ")
	b, a, found := strings.Cut(trimmedLine, " if ")

	for _, r := range ranges {
		var tmp Range
		a2, found2 := strings.CutPrefix(b, "acc + ")
		if found2 {
			n, _ := strconv.Atoi(a2)
			tmp = Range{r[0] - n, r[1] - n}
		} else {
			b2, _ := strings.CutSuffix(b, " - acc")
			n, _ := strconv.Atoi(b2)
			tmp = Range{n - r[1] + 1, n - r[0] + 1}
		}

		if found {
			n, _ := strconv.Atoi(a[6:])
			cont := strings.Contains(a, ">")
			if cont {
				r1 := FilterRange(tmp, n+1, math.MaxInt)
				r2 := FilterRange(r, math.MinInt, n+1)
				newRanges = append(newRanges, r1, r2)
			} else {
				r1 := FilterRange(tmp, math.MinInt, n)
				r2 := FilterRange(r, n, math.MaxInt)
				newRanges = append(newRanges, r1, r2)
			}
		} else {
			newRanges = append(newRanges, tmp)
		}
	}
	return MergeRanges(newRanges)
}

func Part2(input string) int {
	trimmedInput := strings.TrimSpace(input)
	lines := strings.Split(trimmedInput, "\n")

	ranges := []Range{{2026, 2027}}

	for i := len(lines) - 1; i >= 0; i-- {
		ranges = UpdateRanges(lines[i], ranges)
	}

	res := 0
	for _, r := range ranges {
		res += (r[1] - r[0])
	}

	return res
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
