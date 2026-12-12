package main

import (
	"bufio"
	"fmt"
	"os"

	"aoc_2026/lib"
)

// TODO: Change the name and output of this function
func readFile(inputFileName string) (string, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return "", fmt.Errorf("Error opening file %v\n", inputFileName)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		// TODO: Remove this
		fmt.Printf("Line: %v\n", line)
	}

    if err := scanner.Err(); err != nil {
		return "", err
    }

	return "", nil
}

func firstPart(inputFileName string) {
	defer lib.Timer("First part")()

	_, err := readFile(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	// TODO:
}

func secondPart(inputFileName string) {
	defer lib.Timer("Second part")()

	// TODO:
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
