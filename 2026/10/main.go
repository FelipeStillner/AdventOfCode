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

type Point struct {
	x int
	y int
}

func Parse(input string) [][]string {
	trimmedInput := strings.TrimSpace(input)
	sets := strings.Split(trimmedInput, "\n\n")

	labs := make([][]string, 0)

	for _, set := range sets {
		lines := strings.Split(set, "\n")
		lab := make([]string, 0)

		for _, line := range lines {
			lab = append(lab, line)
		}

		labs = append(labs, lab)
	}

	return labs
}

func BFS(labs []string, i, j int) (bool, int) {
	visited := make([][]int, len(labs))
	for r := range visited {
		visited[r] = make([]int, len(labs[r]))
		for s := range visited[r] {
			if labs[r][s] == '#' {
				visited[r][s] = -1
			}
		}
	}

	q := make([]Point, 0)

	visited[i][j] = 1
	q = append(q, Point{i, j})

	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		dist := visited[v.x][v.y]
		c := labs[v.x][v.y]

		if labs[v.x][v.y] == 'S' {
			return true, dist - 1
		}

		if c != '.' && c != '@' {
			continue
		}

		if visited[v.x-1][v.y] == 0 {
			visited[v.x-1][v.y] = dist + 1
			q = append(q, Point{v.x - 1, v.y})
		}

		if visited[v.x+1][v.y] == 0 {
			visited[v.x+1][v.y] = dist + 1
			q = append(q, Point{v.x + 1, v.y})
		}

		if visited[v.x][v.y-1] == 0 {
			visited[v.x][v.y-1] = dist + 1
			q = append(q, Point{v.x, v.y - 1})
		}

		if visited[v.x][v.y+1] == 0 {
			visited[v.x][v.y+1] = dist + 1
			q = append(q, Point{v.x, v.y + 1})
		}
	}

	return false, 0
}

func Part1(input string) int {
	labs := Parse(input)

	total := 1

	for _, lab := range labs {
		labSum := 0
		for i, line := range lab {
			for j, c := range line {
				if c == '@' {
					ok, res := BFS(lab, i, j)
					if ok {
						labSum += res
					}
				}
			}
		}
		total *= labSum
	}

	return total
}

type Positions []Point

func ToKey(p Positions) string {
	s := fmt.Sprintf("%d,%d", p[0].x, p[0].y)

	for i := range len(p) - 1 {
		point := p[i+1]
		pStr := fmt.Sprintf("-%d,%d", point.x, point.y)
		s = s + pStr
	}

	return s
}

func ApplyMovementInOneRobot(lab []string, p Point, sumI, sumJ int) Point {
	i := p.x + sumI
	j := p.y + sumJ
	if lab[i][j] == '#' {
		return p
	}
	return Point{i, j}
}

func ApplyMovement(lab []string, p Positions, sumI, sumJ int) Positions {
	var nextPos Positions
	for _, robot := range p {
		nextPoint := ApplyMovementInOneRobot(lab, robot, sumI, sumJ)
		nextPos = append(nextPos, nextPoint)
	}
	return nextPos
}

func ApplyMovements(lab []string, p Positions) []Positions {
	p1 := ApplyMovement(lab, p, -1, 0)
	p2 := ApplyMovement(lab, p, +1, 0)
	p3 := ApplyMovement(lab, p, 0, -1)
	p4 := ApplyMovement(lab, p, 0, +1)

	return []Positions{p1, p2, p3, p4}
}

func ReachedEnd(lab []string, p Positions) bool {
	for _, pos := range p {
		if lab[pos.x][pos.y] != 'S' {
			return false
		}
	}
	return true
}

func Heuristic(lab []string, p Positions) int {
	x := len(lab) - 2
	qS := len(p)
	delS := (len(lab[0]) - 1) / qS
	y := delS - 1

	maxDist := 0
	for i, point := range p {
		s := Point{x, y + delS*i}
		dist := (s.x - point.x) + (s.y - point.y)
		maxDist = max(maxDist, dist)
	}

	return maxDist
}

func Astar(lab []string, initPos Positions) (bool, int) {
	visited := make(map[string]int)

	q := make([][]Positions, 1000)

	visited[ToKey(initPos)] = 1
	h := Heuristic(lab, initPos)
	q[h] = append(q[h], initPos)

	for f := 0; f < len(q); f++ {
		for len(q[f]) > 0 {
			p := q[f][0]
			q[f] = q[f][1:]
			dist := visited[ToKey(p)]

			if dist-1+Heuristic(lab, p) != f {
				continue
			}

			if ReachedEnd(lab, p) {
				return true, dist - 1
			}

			futPoss := ApplyMovements(lab, p)
			for _, futPos := range futPoss {
				k := ToKey(futPos)
				if visited[k] == 0 || dist+1 < visited[k] {
					visited[k] = dist + 1
					f := dist + Heuristic(lab, futPos)
					q[f] = append(q[f], futPos)
				}
			}
		}
	}

	return false, 0
}

func GetInitialPos(lab []string) Positions {
	var p Positions
	for i, line := range lab {
		for j, c := range line {
			if c == '@' {
				p = append(p, Point{i, j})
			}
		}
	}
	return p
}

func Part2(input string) int {
	labs := Parse(input)

	total := 1

	for _, lab := range labs {
		initPos := GetInitialPos(lab)

		ok, res := Astar(lab, initPos)
		if ok {
			total *= res
		}
	}

	return total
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
