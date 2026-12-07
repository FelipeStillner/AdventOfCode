package main

import (
	_ "embed"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"gonum.org/v1/gonum/mat"
)

//go:embed input.txt
var input string

var Between = 1
var From = 2

type Point struct {
	x      int
	y      int
	solved bool
	seeing bool

	approaches []Approach
}

type Approach struct {
	t    int
	a    string
	b    string
	x    int
	y    int
	from string
}

func Parse(input string) map[string]Point {
	trimmedInput := strings.TrimSpace(input)
	lines := strings.Split(trimmedInput, "\n")
	points := make(map[string]Point)

	for _, line := range lines {
		id, rest, _ := strings.Cut(line, " is ")
		point := points[id]
		var approach Approach
		switch rest[0] {
		case 'b':
			approach.t = Between
			trimmed := strings.TrimLeft(rest, "between ")
			deps := strings.Split(trimmed, " and ")
			approach.a = deps[0]
			approach.b = deps[1]
		case 'a':
			trimmed := strings.TrimLeft(rest, "at ")
			coords := strings.Split(trimmed, ",")
			point.x, _ = strconv.Atoi(coords[0])
			point.y, _ = strconv.Atoi(coords[1])
			point.solved = true
		default:
			approach.t = From
			splited := strings.Split(rest, " from ")
			coords := strings.Split(splited[0], ",")
			approach.x, _ = strconv.Atoi(coords[0])
			approach.y, _ = strconv.Atoi(coords[1])
			approach.from = splited[1]
		}
		point.approaches = append(point.approaches, approach)
		points[id] = point
	}

	return points
}

func SolvePoint(points map[string]Point, id string) bool {
	point := points[id]
	if point.solved {
		return true
	} else if point.seeing {
		return false
	}

	point.seeing = true
	points[id] = point
	solved := false
	for _, approach := range point.approaches {
		switch approach.t {
		case Between:
			if SolvePoint(points, approach.a) && SolvePoint(points, approach.b) {
				pointA := points[approach.a]
				pointB := points[approach.b]
				point.x = (pointA.x + pointB.x) / 2
				point.y = (pointA.y + pointB.y) / 2
				solved = true
			}
		case From:
			if SolvePoint(points, approach.from) {
				pointFrom := points[approach.from]
				point.x = pointFrom.x + approach.x
				point.y = pointFrom.y + approach.y
				solved = true
			}
		}
	}
	point.seeing = false
	points[id] = point
	return solved
}

func Part1(input string) string {
	points := Parse(input)

	SolvePoint(points, "SHOVEL")

	point := points["SHOVEL"]

	return fmt.Sprintf("%d,%d", point.x, point.y)
}

func GetId(translate map[string]int, id string) int {
	if i, ok := translate[id]; ok {
		return i
	}
	i := len(translate)
	translate[id] = i
	return i
}

func ToEquations(points map[string]Point) (map[string]int, [][]float64, [][]float64) {
	translate := make(map[string]int)
	matrix := make([][]float64, 0)
	results := make([][]float64, 0)

	for id, point := range points {
		GetId(translate, id)
		for _, approach := range point.approaches {
			switch approach.t {
			case Between:
				GetId(translate, approach.a)
				GetId(translate, approach.b)
			case From:
				GetId(translate, approach.from)
			}
		}
	}

	size := len(translate)

	for idString, point := range points {
		idNum := GetId(translate, idString)

		for _, approach := range point.approaches {
			line := make([]float64, size)
			result := []float64{0, 0}
			switch approach.t {
			case Between:
				line[idNum] += 2
				line[GetId(translate, approach.a)] -= 1
				line[GetId(translate, approach.b)] -= 1
			case From:
				line[idNum] += 1
				line[GetId(translate, approach.from)] -= 1
				result[0] = float64(approach.x)
				result[1] = float64(approach.y)
			default:
				line[idNum] = 1
				result[0] = float64(point.x)
				result[1] = float64(point.y)
			}
			matrix = append(matrix, line)
			results = append(results, result)
		}
	}

	return translate, matrix, results
}

func To1Dim(a [][]float64) []float64 {
	line := make([]float64, 0)

	for _, l := range a {
		for _, x := range l {
			line = append(line, x)
		}
	}
	return line
}

func Part2(input string) string {
	points := Parse(input)
	translate, matrix, results := ToEquations(points)

	A := mat.NewDense(len(matrix), len(matrix[0]), To1Dim(matrix))
	B := mat.NewDense(len(matrix), 2, To1Dim(results))

	var X mat.Dense
	if err := X.Solve(A, B); err != nil {
		log.Fatal(err)
	}

	WMDTGW := translate["WMDTGW"]
	fmt.Printf("WMDTGW %.0f,%.0f\n", X.At(WMDTGW, 0), X.At(WMDTGW, 1))

	BWRCW := translate["BWRCW"]
	fmt.Printf("BWRCW %.0f,%.0f\n", X.At(BWRCW, 0), X.At(BWRCW, 1))

	RPQHRH := translate["RPQHRH"]
	fmt.Printf("RPQHRH %.0f,%.0f\n", X.At(RPQHRH, 0), X.At(RPQHRH, 1))

	treasure := translate["X"]
	return fmt.Sprintf("%.0f,%.0f\n", X.At(treasure, 0), X.At(treasure, 1))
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
