package main

import (
	_ "embed"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

//go:embed input.txt
var input string

type Tile int

const (
	Obs Tile = iota
	Dam
	VTr
	HTr
	TLTr
	TRTr
	BLTr
	BRTr
)

var values = map[Tile]int{
	Obs:  0,
	Dam:  0,
	VTr:  2,
	HTr:  3,
	BRTr: 5,
	BLTr: 7,
	TRTr: 11,
	TLTr: 13,
}

func Parse(input string) [][]Tile {
	trimmedInput := strings.TrimSpace(input)
	lines := strings.Split(trimmedInput, "\n")

	grid := make([][]Tile, len(lines))
	for i, line := range lines {
		grid[i] = make([]Tile, len(lines[0]))

		for j, c := range line {
			switch c {
			case '.':
				grid[i][j] = Dam
			case '#':
				grid[i][j] = Obs
			case '|':
				grid[i][j] = VTr
			case '-':
				grid[i][j] = HTr
			case 'F':
				grid[i][j] = BRTr
			case 'J':
				grid[i][j] = TLTr
			case 'L':
				grid[i][j] = TRTr
			case '7':
				grid[i][j] = BLTr
			}
		}
	}

	return grid
}

type Validation int

const (
	V Validation = iota
	I
	U
)

func Connections(grid [][]Tile, i, j int) (Validation, Validation, Validation, Validation) {
	t := I
	if i > 0 {
		value := grid[i-1][j]
		if slices.Contains([]Tile{VTr, BLTr, BRTr}, value) {
			t = V
		} else if value == Dam {
			t = U
		}
	}

	b := I
	if i < len(grid)-1 {
		value := grid[i+1][j]
		if slices.Contains([]Tile{VTr, TLTr, TRTr}, value) {
			b = V
		} else if value == Dam {
			b = U
		}
	}

	l := I
	if j > 0 {
		value := grid[i][j-1]
		if slices.Contains([]Tile{HTr, TRTr, BRTr}, value) {
			l = V
		} else if value == Dam {
			l = U
		}
	}

	r := I
	if j < len(grid[0])-1 {
		value := grid[i][j+1]
		if slices.Contains([]Tile{HTr, BLTr, TLTr}, value) {
			r = V
		} else if value == Dam {
			r = U
		}
	}

	return t, b, l, r
}

func GetPossibleTiles(grid [][]Tile, i, j int) []Tile {
	possibleValues := []Tile{VTr, HTr, TLTr, TRTr, BLTr, BRTr}

	t, b, l, r := Connections(grid, i, j)

	switch t {
	case V:
		possibleValues = slices.DeleteFunc(possibleValues, func(v Tile) bool {
			return slices.Contains([]Tile{HTr, BLTr, BRTr}, v)
		})
	case I:
		possibleValues = slices.DeleteFunc(possibleValues, func(v Tile) bool {
			return slices.Contains([]Tile{VTr, TLTr, TRTr}, v)
		})
	}

	switch b {
	case V:
		possibleValues = slices.DeleteFunc(possibleValues, func(v Tile) bool {
			return slices.Contains([]Tile{HTr, TLTr, TRTr}, v)
		})
	case I:
		possibleValues = slices.DeleteFunc(possibleValues, func(v Tile) bool {
			return slices.Contains([]Tile{VTr, BLTr, BRTr}, v)
		})
	}

	switch l {
	case V:
		possibleValues = slices.DeleteFunc(possibleValues, func(v Tile) bool {
			return slices.Contains([]Tile{VTr, BRTr, TRTr}, v)
		})
	case I:
		possibleValues = slices.DeleteFunc(possibleValues, func(v Tile) bool {
			return slices.Contains([]Tile{HTr, TLTr, BLTr}, v)
		})
	}

	switch r {
	case V:
		possibleValues = slices.DeleteFunc(possibleValues, func(v Tile) bool {
			return slices.Contains([]Tile{VTr, TLTr, BLTr}, v)
		})
	case I:
		possibleValues = slices.DeleteFunc(possibleValues, func(v Tile) bool {
			return slices.Contains([]Tile{HTr, BRTr, TRTr}, v)
		})
	}

	return possibleValues
}

func CompleteGrid(grid [][]Tile) {
	changed := true
	for changed {
		changed = false
		for i := range grid {
			for j, tile := range grid[i] {
				if tile != Dam {
					continue
				}
				possibleValues := GetPossibleTiles(grid, i, j)
				if len(possibleValues) == 1 {
					grid[i][j] = possibleValues[0]
					changed = true
				}
			}
		}
	}
}

func GetTotalValue(grid [][]Tile) int {
	totalValue := 0

	for i, line := range grid {
		for j, tile := range line {
			factor := 1 + i + j*1000
			tileValue := values[tile]
			value := tileValue * factor
			totalValue += value
		}
	}

	return totalValue
}

func PrintBoard(grid [][]Tile) {
	chars := map[Tile]rune{
		Obs:  '#',
		Dam:  '.',
		VTr:  '|',
		HTr:  '-',
		BRTr: 'F',
		BLTr: '7',
		TRTr: 'L',
		TLTr: 'J',
	}
	fmt.Println("\nGrid:")
	for _, line := range grid {
		for _, tile := range line {
			fmt.Print(string(chars[tile]))
		}
		fmt.Println()
	}
}

func Part1(input string) int {
	grid := Parse(input)

	CompleteGrid(grid)

	value := GetTotalValue(grid)

	return value
}

func CopyGrid(grid [][]Tile) [][]Tile {
	nextGrid := make([][]Tile, len(grid))

	for i, line := range grid {
		nextGrid[i] = make([]Tile, len(line))
		copy(nextGrid[i], line)
	}

	return nextGrid
}

type Direction int

const (
	L Direction = iota
	R
	T
	B
	None
)

func To(from Direction, tile Tile) Direction {
	switch from {
	case L:
		switch tile {
		case HTr:
			return R
		case TLTr:
			return T
		case BLTr:
			return B
		}
	case R:
		switch tile {
		case HTr:
			return L
		case TRTr:
			return T
		case BRTr:
			return B
		}
	case T:
		switch tile {
		case VTr:
			return B
		case TLTr:
			return L
		case TRTr:
			return R
		}
	case B:
		switch tile {
		case VTr:
			return T
		case BLTr:
			return L
		case BRTr:
			return R
		}
	}
	return None
}

func IsCycle(grid [][]Tile, i, j int, travelMap [][]int, from Direction, color int) bool {
	if i < 0 || i >= len(grid) || j < 0 || j >= len(grid[i]) {
		return false
	}

	to := To(from, grid[i][j])
	if to == None {
		return false
	}

	if travelMap[i][j] == color {
		return true
	} else if travelMap[i][j] != 0 {
		return false
	}

	travelMap[i][j] = color

	nextI := i
	switch to {
	case T:
		nextI--
	case B:
		nextI++
	}

	nextJ := j
	switch to {
	case L:
		nextJ--
	case R:
		nextJ++
	}

	var nextFrom Direction

	switch to {
	case T:
		nextFrom = B
	case B:
		nextFrom = T
	case R:
		nextFrom = L
	case L:
		nextFrom = R
	}

	return IsCycle(grid, nextI, nextJ, travelMap, nextFrom, color)
}

func CountCycles(grid [][]Tile) int {
	travelMap := make([][]int, len(grid))
	for i, line := range grid {
		travelMap[i] = make([]int, len(line))
	}

	cycleAmount := 0
	color := 1

	for i, line := range grid {
		for j, tile := range line {
			if travelMap[i][j] != 0 {
				continue
			}

			isCycle := false
			switch tile {
			case VTr:
				IsCycle(grid, i+1, j, travelMap, T, color)
				isCycle = IsCycle(grid, i-1, j, travelMap, B, color)
			case HTr:
				IsCycle(grid, i, j+1, travelMap, L, color)
				isCycle = IsCycle(grid, i, j-1, travelMap, R, color)
			case TLTr:
				IsCycle(grid, i-1, j, travelMap, B, color)
				isCycle = IsCycle(grid, i, j-1, travelMap, R, color)
			case TRTr:
				IsCycle(grid, i-1, j, travelMap, B, color)
				isCycle = IsCycle(grid, i, j+1, travelMap, L, color)
			case BLTr:
				IsCycle(grid, i+1, j, travelMap, T, color)
				isCycle = IsCycle(grid, i, j-1, travelMap, R, color)
			case BRTr:
				IsCycle(grid, i+1, j, travelMap, T, color)
				isCycle = IsCycle(grid, i, j+1, travelMap, L, color)
			}

			if isCycle {
				cycleAmount++
			}
			if cycleAmount > 1 {
				return 2
			}
			color++
		}
	}

	return cycleAmount
}

func ContainsDam(grid [][]Tile) (bool, int, int) {
	for i, line := range grid {
		for j, tile := range line {
			if tile == Dam {
				return true, i, j
			}
		}
	}
	return false, 0, 0
}

func Search(grid [][]Tile) (bool, [][]Tile) {
	CompleteGrid(grid)

	cyclesAmount := CountCycles(grid)
	damaged, i, j := ContainsDam(grid)

	if !damaged && cyclesAmount == 1 {
		return true, grid
	} else if cyclesAmount > 0 {
		return false, nil
	}

	possibleValues := GetPossibleTiles(grid, i, j)

	for _, value := range possibleValues {
		nextGrid := CopyGrid(grid)
		nextGrid[i][j] = value
		if valid, finalGrid := Search(nextGrid); valid {
			return valid, finalGrid
		}
	}

	return false, nil
}

func Part2(input string) int {
	grid := Parse(input)

	_, grid = Search(grid)

	value := GetTotalValue(grid)

	return value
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
