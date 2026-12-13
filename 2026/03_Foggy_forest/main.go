package main

import (
	"bufio"
	"fmt"
	"os"

	"aoc_2026/lib"
)

func readGrid(inputFileName string) ([][]int, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, fmt.Errorf("Error opening file %v\n", inputFileName)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var grid [][]int

	for scanner.Scan() {
		line := scanner.Text()

		row := make([]int, len(line))

		for i, c := range line {
			switch c {
			case '#':
				row[i] = 1
			case '.':
				row[i] = 0
			default:
				return nil, fmt.Errorf("unrecognized grid character %v", c)
			}
		}

		grid = append(grid, row)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return grid, nil
}

func countSquares(grid [][]int, withRotations bool) int {
	nrSquares := 0

	nrRows := len(grid)
	nrCols := len(grid[0])

	for i := range nrRows {
		for j := range nrCols {
			if grid[i][j] != 1 {
				continue
			}
			maxSide := min(nrRows-i-1, nrCols-j-1)
			for side := 1; side <= maxSide; side++ {
				if !withRotations {
					if grid[i+side][j] == 1 && grid[i][j+side] == 1 && grid[i+side][j+side] == 1 {
						nrSquares += 1
					}
				} else {
					for rotation := range min(nrRows, nrCols) {
						if j-rotation >= 0 && i+side+rotation < nrRows && j+side-rotation >= 0 {
							if grid[i+side][j-rotation] == 1 &&
								grid[i+rotation][j+side] == 1 &&
								grid[i+side+rotation][j+side-rotation] == 1 {
								nrSquares += 1
							}
						}
					}
				}
			}
		}
	}

	return nrSquares
}

func firstPart(inputFileName string) {
	defer lib.Timer("First part")()

	grid, err := readGrid(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	nrSquares := countSquares(grid, false)

	fmt.Printf("Number of squares: %v\n", nrSquares)
}

func secondPart(inputFileName string) {
	defer lib.Timer("Second part")()

	grid, err := readGrid(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	nrSquares := countSquares(grid, true)

	fmt.Printf("Number of squares: %v\n", nrSquares)
}

func main() {
	fmt.Println()

	if len(os.Args) < 2 {
		fmt.Println("Usage:\n\t./main <input_file>")
		os.Exit(1)
	}

	inputFileName := os.Args[1]

	firstPart(inputFileName)

	secondPart(inputFileName)
}
