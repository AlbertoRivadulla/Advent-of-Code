package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"aoc_2026/lib"
)

type Coords struct {
	x int
	y int
}

func getListOfConnections(inputFileName string) (map[int][]int, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, fmt.Errorf("Error opening file %v\n", inputFileName)
	}
	defer file.Close()

	// reAppend := regexp.MustCompile(`\[(\d)\]`)

	connections := map[int][]int{}

	// First pass: find the number of points
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		parts := strings.Split(line, "-")

		leftNr, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, err
		}
		rightNrs := strings.Split(parts[1], ",")

		_, ok := connections[leftNr]
		if !ok {
			connections[leftNr] = make([]int, 0)
		}

		for _, rightNrString := range rightNrs {
			rightNr, err := strconv.Atoi(rightNrString)
			if err != nil {
				return nil, err
			}

			connections[leftNr] = append(connections[leftNr], rightNr)

			_, ok := connections[rightNr]
			if !ok {
				connections[rightNr] = make([]int, 0)
			}

			connections[rightNr] = append(connections[rightNr], leftNr)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return connections, nil
}

func findNrInMiddle(connections map[int][]int) int {
	// Find corners and edges
	nrsInCorners := []int{}
	nrsInLevels := map[int][]int{}
	thisLevel := 0 // Level 0 are numbers in the edge
	processed := map[int]bool{}
	countProcessed := 0

	nrsInLevels[thisLevel] = []int{}

	for nr := range connections {
		switch len(connections[nr]) {
		case 2:
			nrsInCorners = append(nrsInCorners, nr)
			processed[nr-1] = true
			countProcessed += 1
		case 3:
			nrsInLevels[thisLevel] = append(nrsInLevels[thisLevel], nr)
			processed[nr-1] = true
			countProcessed += 1
		}
	}

	for countProcessed < len(connections) {
		thisLevel += 1
		nrsInLevels[thisLevel] = []int{}

		// Find numbers at the current level
		for nr := range connections {
			if processed[nr-1] {
				continue
			}
			for _, neighbor := range connections[nr] {
				if slices.Contains(nrsInLevels[thisLevel-1], neighbor) {
					nrsInLevels[thisLevel] = append(nrsInLevels[thisLevel], nr)
					processed[nr-1] = true
					countProcessed += 1
					break
				}
			}
		}
	}

	return nrsInLevels[thisLevel][0]
}

func firstPart(inputFileName string) {
	defer lib.Timer("First part")()

	connections, err := getListOfConnections(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	nrInMiddle := findNrInMiddle(connections)

	fmt.Printf("Number in the middle: %v\n", nrInMiddle)
}

func buildGrid(connections map[int][]int) map[int]Coords {
	// Find the first corner
	var corner int
	for nr := range connections {
		if len(connections[nr]) == 2 {
			corner = nr
			break
		}
	}

	// Place the known corner at (0, 0)
	grid := map[int]Coords{
		corner: {0, 0},
	}

	// Iterate over the top row
	x := 1
	currNr := corner
	lastRow := []int{corner}
	for {
		// Find the next number
		for _, conn := range connections[currNr] {
			if len(connections[conn]) == 2 || len(connections[conn]) == 3 {
				_, ok := grid[conn]
				if !ok {
					currNr = conn
					break
				}
			}
		}

		grid[currNr] = Coords{x, 0}
		lastRow = append(lastRow, currNr)
		x += 1

		if len(connections[currNr]) == 2 {
			break
		}
	}

	// Iterate over the next rows
	sideLen := x
	x = 0
	thisRow := []int{}
	for y := 1; y < sideLen; y++ {
		// Find the numbers below the current row
		for x, thisNr := range lastRow {
			for _, conn := range connections[thisNr] {
				_, ok := grid[conn]
				if !ok {
					thisRow = append(thisRow, conn)
					grid[conn] = Coords{x, y}
					break
				}
			}
		}

		lastRow = thisRow
		thisRow = nil
		x = 0
	}

	return grid
}

func transformPoint(coords Coords, variant int) Coords {
	// Variant is a 3-bit number, where each bit toggles one of the three operations
	transformed := coords

	if variant&(1<<0) != 0 {
		// Swap axes
		transformed.x = coords.y
		transformed.y = coords.x
	}
	if variant&(1<<1) != 0 {
		// Flip first axis
		transformed.x = -transformed.x
	}
	if variant&(1<<2) != 0 {
		// Flip second axis
		transformed.y = -transformed.y
	}

	return transformed
}

func getPositionOfLight(connections map[int][]int, knownPositions map[int]Coords, lightNumber int) (Coords, error) {
	// Find the position of every light in an arbitrary system of coordinates
	grid := buildGrid(connections)

	if len(grid) != len(connections) {
		return Coords{}, fmt.Errorf(
			"The number of elements in the grid (%v) is not the same as the number of points (%v)\n",
			len(grid),
			len(connections),
		)
	}

	// Find the rotation and/or filp that puts the given lights in their known positions
	for variant := range 8 {
		// Find the transformed position and offset of the first known number
		firstKnown := 1
		transformedFirst := transformPoint(grid[firstKnown], variant)
		offset := Coords{knownPositions[firstKnown].x - transformedFirst.x, knownPositions[firstKnown].y - transformedFirst.y}

		// Check if all known numbers lie in their corresponding positions
		correctVariant := true
		for nr := range knownPositions {
			transformedOther := transformPoint(grid[nr], variant)
			transformedOther.x += offset.x
			transformedOther.y += offset.y

			if transformedOther.x != knownPositions[nr].x || transformedOther.y != knownPositions[nr].y {
				correctVariant = false
				break
			}
		}

		if correctVariant {
			// Find the position of the asked light
			output := transformPoint(grid[lightNumber], variant)
			output.x += offset.x
			output.y += offset.y
			return output, nil
		}
	}

	return Coords{}, fmt.Errorf("Position of light %v not found", lightNumber)
}

func secondPart(inputFileName string) {
	defer lib.Timer("Second part")()

	// knownPositions := map[int]Coords{
	// 	1: {11, 20},
	// 	2: {10, 22},
	// 	3: {12, 20},
	// }
	// lightNumber := 7

	knownPositions := map[int]Coords{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}
	lightNumber := 2026

	connections, err := getListOfConnections(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	position, err := getPositionOfLight(connections, knownPositions, lightNumber)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	fmt.Printf("Position of light: (%v,%v)\n", position.x, position.y)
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
