package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"

	"aoc_2026/lib"
)

func getIDs(inputFileName string) ([]int, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, fmt.Errorf("Error opening file %v\n", inputFileName)
	}
	defer file.Close()

	var ids []int
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		thisId, err := strconv.Atoi(line)
		if err != nil {
			return ids, fmt.Errorf("Error: Not able to convert %v to an int", line)
		}

		ids = append(ids, thisId)
	}

    if err := scanner.Err(); err != nil {
		return nil, err
    }

	return ids, nil
}

type Count struct {
	value int
	count int
}

func getCounts(ids []int) []Count {
	idsSorted := make([]int, len(ids))
	copy(idsSorted, ids)
	sort.Ints(idsSorted)

	var counts []Count

	lastValue := -1
	for _, value := range idsSorted {
		if value != lastValue {
			counts = append(counts, Count{
				value: value,
				count: 0,
			})
			lastValue = value
		}

		counts[len(counts)-1].count += 1
	}

	return counts
}

func getMostCommon(ids []int, nrMostCommon int) []int {
	counts := getCounts(ids)

	// Sor the counts so the largest are in the beginning
	sort.Slice(counts, func(i, j int) bool {
		return counts[i].count > counts[j].count
	})

	mostCommon := make([]int, nrMostCommon)

	for i := range nrMostCommon {
		mostCommon[i] = counts[i].value
	}

	return mostCommon
}

func getLeastCommon(ids []int, nrLeastCommon int) []int {
	counts := getCounts(ids)

	// Sor the counts so the smallest are in the beginning
	sort.Slice(counts, func(i, j int) bool {
		return counts[i].count < counts[j].count
	})

	mostCommon := make([]int, nrLeastCommon)

	for i := range nrLeastCommon {
		mostCommon[i] = counts[i].value
	}

	return mostCommon
}

func firstPart(inputFileName string) {
	defer lib.Timer("First part")()

	ids, err := getIDs(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	mostCommon := getMostCommon(ids, 3)

	// Get the product of the most common IDs
	product := 1
	for _, id := range mostCommon {
		product *= id
	}

	fmt.Printf("Product of the most common IDs: %v\n", product)
}

func secondPart(inputFileName string) {
	defer lib.Timer("Second part")()

	ids, err := getIDs(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	leastCommon := getLeastCommon(ids, 3)

	// Get the product of the least common IDs
	product := 1
	for _, id := range leastCommon {
		product *= id
	}

	fmt.Printf("Product of the least common IDs: %v\n", product)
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
