package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"aoc_2026/lib"
)

var colorMap = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func readBarcodes(inputFileName string) ([]string, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, fmt.Errorf("Error opening file %v\n", inputFileName)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var barcodes []string
	for scanner.Scan() {
		line := scanner.Text()

		barcodes = append(barcodes, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return barcodes, nil
}

func patternRepeats(instructions, tail string) bool {
	nrInstr := len(instructions)
	for i := range len(tail) {
		tailCh := tail[i]
		instrCh := instructions[i%nrInstr]
		if tailCh != instrCh && (tailCh != '?' && instrCh != '?') {
			return false
		}
	}

	if len(tail) < nrInstr {
		return true
	}

	return patternRepeats(tail[:nrInstr], tail[nrInstr:])
}

func findNumberOfInstructions(barcode string) int {
	for nrInstr := 1; nrInstr <= len(barcode); nrInstr++ {
		if patternRepeats(barcode[:nrInstr], barcode[nrInstr:]) {
			return nrInstr
		}
	}

	return len(barcode)
}

func firstPart(inputFileName string) {
	defer lib.Timer("First part")()

	barcodes, err := readBarcodes(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	totalNrInstructions := 0
	for _, barcode := range barcodes {
		nrInstructions := findNumberOfInstructions(barcode)
		totalNrInstructions += nrInstructions
	}

	fmt.Printf("Total number of instructions %v\n", totalNrInstructions)
}

func secondPart(inputFileName string) {
	defer lib.Timer("Second part")()

	barcodes, err := readBarcodes(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	singleBarcode := strings.Join(barcodes, "")

	nrInstructions := findNumberOfInstructions(singleBarcode)

	fmt.Printf("Number of instructions %v\n", nrInstructions)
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
