package main

import (
	_ "embed"
	"fmt"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

//go:embed input.txt
var input string

func F1_Append(n int, a int) int {
	return n*10 + a
}

func F2_Mult(n int, a int) int {
	return n * a
}

func F3_Div(n int, a int) int {
	return n / a
}

func F4_Subs(n int, a int, b int) int {
	n_str := strconv.Itoa(n)
	a_str := strconv.Itoa(a)
	b_str := strconv.Itoa(b)
	str := strings.ReplaceAll(n_str, a_str, b_str)
	n, _ = strconv.Atoi(str)
	return n
}

func F5_Oct(n int) int {
	str := strconv.FormatInt(int64(n), 8)
	result, _ := strconv.Atoi(str)
	return result
}

func F6_Bksp(n int) int {
	return n / 10
}

func Parse(input string) []func(int) int {
	trimmedInput := strings.TrimSpace(input)
	ops := strings.Split(trimmedInput, " ")
	functions := make([]func(int) int, 0)
	for _, op := range ops {
		op = strings.TrimRight(op, "]")
		op = strings.TrimLeft(op, "[")
		if op == "bksp" {
			functions = append(functions, F6_Bksp)
		} else if op == "oct" {
			functions = append(functions, F5_Oct)
		} else if op[0] == '*' {
			a, _ := strconv.Atoi(op[1:])
			f := func(n int) int { return F2_Mult(n, a) }
			functions = append(functions, f)
		} else if op[0] == '/' {
			a, _ := strconv.Atoi(op[1:])
			f := func(n int) int { return F3_Div(n, a) }
			functions = append(functions, f)
		} else if strings.Contains(op, "->") {
			parts := strings.Split(op, "->")
			a, _ := strconv.Atoi(parts[0])
			b, _ := strconv.Atoi(parts[1])
			f := func(n int) int { return F4_Subs(n, a, b) }
			functions = append(functions, f)
		} else {
			a, _ := strconv.Atoi(op)
			f := func(n int) int { return F1_Append(n, a) }
			functions = append(functions, f)
		}
	}
	return functions
}

func Part1(input string) int {
	functions := Parse(input)
	set := make(map[int]bool)

	for _, f1 := range functions {
		for _, f2 := range functions {
			for _, f3 := range functions {
				res := f3(f2(f1(0)))
				set[res] = true
			}
		}
	}

	sum := 0
	for n := range set {
		sum += n
	}

	return sum
}

func DFS(functions []func(int) int, number int, visited map[int]bool) {
	visited[number] = true
	for _, f := range functions {
		res := f(number)
		if !visited[res] && res < 10000 {
			DFS(functions, res, visited)
		}
	}
}

func Part2(input string) int {
	functions := Parse(input)
	visited := make(map[int]bool)

	DFS(functions, 0, visited)

	sum := 0
	for n := range visited {
		sum += n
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
