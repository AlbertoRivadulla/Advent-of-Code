package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"

	"aoc_2026/lib"
)

const nrColors int = 6

var colorMap = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func readProgram(inputFileName string) (string, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return "", fmt.Errorf("Error opening file %v\n", inputFileName)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// Read a single line
	scanner.Scan()
	line := scanner.Text()

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return line, nil
}

func countStepsInProgram(program string) int {
	nrSteps := 0
	currPos := colorMap['r']

	for _, c := range program {
		nextPos := colorMap[c]

		if nextPos == currPos {
			nrSteps += nrColors
		} else {
			nrSteps += (nextPos - currPos + nrColors) % nrColors
		}

		currPos = nextPos
	}

	return nrSteps
}

func firstPart(inputFileName string) {
	defer lib.Timer("First part")()

	program, err := readProgram(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	nrSteps := countStepsInProgram(program)

	fmt.Printf("Number of steps: %v\n", nrSteps)
}

func sortProgramMaxDistance(program string) string {
	runeSlice := []rune(program)

	fmt.Println(string(runeSlice))

	// Sort the slice in ascending order. This leaves the 'r' in the beginning.
	slices.SortFunc(runeSlice, func(a, b rune) int {
		return cmp.Compare(colorMap[a], colorMap[b])
	})

	fmt.Println(string(runeSlice))

	// Sort the slice in reverse order, but leave the 'r' in the beginning.
	nrRed := 0
	for _, c := range runeSlice {
		if c != 'r' {
			break
		}
		nrRed += 1
	}

	runeSliceNoRed := runeSlice[nrRed:]

	slices.SortFunc(runeSliceNoRed, func(a, b rune) int {
		return cmp.Compare(colorMap[b], colorMap[a])
	})

	return string(runeSlice)
}

func secondPart(inputFileName string) {
	defer lib.Timer("Second part")()

	program, err := readProgram(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	sortedProgram := sortProgramMaxDistance(program)

	nrSteps := countStepsInProgram(sortedProgram)

	fmt.Printf("Number of steps: %v\n", nrSteps)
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
