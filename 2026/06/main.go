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

func Parse(input string) map[int][]int {
	trimmedInput := strings.TrimSpace(input)
	lines := strings.Split(trimmedInput, "\n")
	graph := make(map[int][]int)

	for _, line := range lines {
		node, neighborsStr, _ := strings.Cut(line, "-")
		nodeInt, _ := strconv.Atoi(node)
		neighbors := strings.Split(neighborsStr, ",")
		for _, neighborStr := range neighbors {
			neighbor, _ := strconv.Atoi(neighborStr)
			graph[nodeInt] = append(graph[nodeInt], neighbor)
			graph[neighbor] = append(graph[neighbor], nodeInt)
		}
	}

	return graph
}

func GetNodesByDegree(graph map[int][]int, degree int, deleted map[int]bool) []int {
	var nodes []int
	for node, neighbors := range graph {
		if deleted[node] {
			continue
		}
		count := 0
		for _, n := range neighbors {
			if !deleted[n] {
				count++
			}
		}
		if count == degree {
			nodes = append(nodes, node)
		}

	}
	return nodes
}

func RemoveNodes(graph map[int][]int, nodes []int, deleted map[int]bool) {
	for _, node := range nodes {
		deleted[node] = true
	}
}

func Part1(input string) int {
	graph := Parse(input)

	deleted := make(map[int]bool)

	dg2 := GetNodesByDegree(graph, 2, deleted)
	for len(dg2) > 1 {
		dg3 := GetNodesByDegree(graph, 3, deleted)
		RemoveNodes(graph, dg2, deleted)
		RemoveNodes(graph, dg3, deleted)
		dg2 = GetNodesByDegree(graph, 2, deleted)
	}

	center := GetNodesByDegree(graph, 0, deleted)[0]

	return center
}

func GetNonDeletedNeighbor(graph map[int][]int, id int, deleted map[int]bool) int {
	for _, neighbor := range graph[id] {
		if !deleted[neighbor] {
			return neighbor
		}
	}
	return 0
}

func PutCornersOnGrid(graph map[int][]int, grid [][]int, i int, deleted map[int]bool) {
	grid[i][i] = GetNonDeletedNeighbor(graph, grid[i-1][i], deleted)
	grid[i][40-i] = GetNonDeletedNeighbor(graph, grid[i-1][40-i], deleted)
	grid[40-i][i] = GetNonDeletedNeighbor(graph, grid[40-i+1][i], deleted)
	grid[40-i][40-i] = GetNonDeletedNeighbor(graph, grid[40-i+1][40-i], deleted)
}

func PutSidesOnGrid(graph map[int][]int, grid [][]int, i int, deleted map[int]bool) {
	last := len(grid) - 1 - i
	for j := i + 1; j < last; j++ {
		grid[i][j] = GetNonDeletedNeighbor(graph, grid[i-1][j], deleted)
		grid[last][j] = GetNonDeletedNeighbor(graph, grid[last+1][j], deleted)
		grid[j][i] = GetNonDeletedNeighbor(graph, grid[j][i-1], deleted)
		grid[j][last] = GetNonDeletedNeighbor(graph, grid[j][last+1], deleted)
	}
}

// AI Generated - I was too lazy to implement this function.
func walkBorder(graph map[int][]int, grid [][]int) {
	last := len(grid) - 1
	var path [][2]int
	for c := 0; c < last; c++ {
		path = append(path, [2]int{0, c})
	}
	for r := 0; r < last; r++ {
		path = append(path, [2]int{r, last})
	}
	for c := last; c > 0; c-- {
		path = append(path, [2]int{last, c})
	}
	for r := last; r > 0; r-- {
		path = append(path, [2]int{r, 0})
	}

	prev, cur := -1, grid[0][0]
	for _, p := range path[1:] {
		for _, n := range graph[cur] {
			if n != prev && len(graph[n]) < 4 {
				prev, cur = cur, n
				break
			}
		}
		grid[p[0]][p[1]] = cur
	}
}

func Part2(input string) int {
	graph := Parse(input)

	deleted := make(map[int]bool)

	grid := make([][]int, 41)
	for i := range grid {
		grid[i] = make([]int, 41)
		for j := range grid[i] {
			grid[i][j] = -1
		}
	}

	corners := GetNodesByDegree(graph, 2, deleted)

	grid[0][0] = corners[0]
	grid[40][0] = corners[1]
	grid[0][40] = corners[2]
	grid[40][40] = corners[3]

	walkBorder(graph, grid)

	for i := 1; i <= 20; i++ {
		dg2 := GetNodesByDegree(graph, 2, deleted)
		dg3 := GetNodesByDegree(graph, 3, deleted)
		RemoveNodes(graph, dg2, deleted)
		RemoveNodes(graph, dg3, deleted)
		PutCornersOnGrid(graph, grid, i, deleted)
		PutSidesOnGrid(graph, grid, i, deleted)
	}

	for _, l := range grid {
		fmt.Println()
		for _, v := range l {
			fmt.Print(v, " ")
		}
	}

	return 0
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
