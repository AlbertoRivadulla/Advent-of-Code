package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"aoc_2026/lib"
)

type Button interface {
	Apply(input int) int
}

type AppendBtn struct {
	value int
}

func (b AppendBtn) Apply(input int) int {
	return input*10 + b.value
}

type MultiplyBtn struct {
	value int
}

func (b MultiplyBtn) Apply(input int) int {
	return input * b.value
}

type DivideBtn struct {
	value int
}

func (b DivideBtn) Apply(input int) int {
	return input / b.value
}

type ReplaceDigitBtn struct {
	oldDigit string
	newDigit string
}

func (b ReplaceDigitBtn) Apply(input int) int {
	inputStr := strconv.Itoa(input)

	outputStr := strings.ReplaceAll(inputStr, b.oldDigit, b.newDigit)

	output, err := strconv.Atoi(outputStr)
	if err != nil {
		fmt.Printf("Error in ReplaceDigitBtn: %v\n", err.Error())
		return 0
	}

	return output
}

type OctalBtn struct {
}

func (b OctalBtn) Apply(input int) int {
	output := 0
	factor := 1

	for input > 0 {
		remainder := input % 8
		input /= 8
		output += remainder * factor
		factor *= 10
	}

	return output
}

type BkspBtn struct {
}

func (b BkspBtn) Apply(input int) int {
	return input / 10
}

func parseButton(btnString string) Button {
	reAppend := regexp.MustCompile(`\[(\d)\]`)
	matches := reAppend.FindStringSubmatch(btnString)
	if matches != nil {
		value, _ := strconv.Atoi(matches[1])
		return AppendBtn{value}
	}

	reMultiply := regexp.MustCompile(`\[\*(\d)\]`)
	matches = reMultiply.FindStringSubmatch(btnString)
	if matches != nil {
		value, _ := strconv.Atoi(matches[1])
		return MultiplyBtn{value}
	}

	reDivide := regexp.MustCompile(`\[\/(\d)\]`)
	matches = reDivide.FindStringSubmatch(btnString)
	if matches != nil {
		value, _ := strconv.Atoi(matches[1])
		return DivideBtn{value}
	}

	reReplaceDigit := regexp.MustCompile(`\[(\d)->(\d)\]`)
	matches = reReplaceDigit.FindStringSubmatch(btnString)
	if matches != nil {
		return ReplaceDigitBtn{matches[1], matches[2]}
	}

	reOctal := regexp.MustCompile(`\[oct\]`)
	matches = reOctal.FindStringSubmatch(btnString)
	if matches != nil {
		return OctalBtn{}
	}

	reBackspace := regexp.MustCompile(`\[bksp\]`)
	matches = reBackspace.FindStringSubmatch(btnString)
	if matches != nil {
		return BkspBtn{}
	}

	return nil
}

func readButtonList(inputFileName string) ([]Button, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, fmt.Errorf("Error opening file %v\n", inputFileName)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// Read a single line
	scanner.Scan()
	line := scanner.Text()

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	fields := strings.Fields(line)
	buttons := []Button{}
	for _, btnString := range fields {
		buttons = append(buttons, parseButton(btnString))
	}

	return buttons, nil
}

func findReachableNumbers(buttonList []Button, nrPresses int) []int {

	startNr := 0

	set := findReachableFromStart(startNr, buttonList, nrPresses)

	nrList := []int{}
	for nr := range set {
		nrList = append(nrList, nr)
	}

	return nrList
}

func findReachableFromStart(startNr int, buttonList []Button, nrPresses int) map[int]struct{} {
	reachable := make(map[int]struct{})

	reachable[startNr] = struct{}{}

	if nrPresses == 0 {
		reachable[startNr] = struct{}{}
	} else {
		for _, btn := range buttonList {
			nextStart := btn.Apply(startNr)

			reachableFromNext := findReachableFromStart(nextStart, buttonList, nrPresses-1)

			for k := range reachableFromNext {
				reachable[k] = struct{}{}
			}
		}
	}

	return reachable
}

func findReachableNumbersBelowMax(buttonList []Button, max int) []int {
	startNr := 0

	set := make(map[int]struct{})
	visited := make([]int, max)
	findReachableFromStartBelowMax(startNr, buttonList, set, visited, max)

	nrList := []int{}
	for nr := range set {
		nrList = append(nrList, nr)
	}

	return nrList
}

func findReachableFromStartBelowMax(startNr int, buttonList []Button, reachable map[int]struct{}, visited []int, max int) map[int]struct{} {
	nextNumbers := []int{}
	for _, btn := range buttonList {
		output := btn.Apply(startNr)
		if output < max && visited[output] != 1 {
			visited[output] = 1
			nextNumbers = append(nextNumbers, output)
			reachable[output] = struct{}{}
		}
	}

	if len(nextNumbers) > 0 {
		for _, nr := range nextNumbers {
			findReachableFromStartBelowMax(nr, buttonList, reachable, visited, max)
		}
	}

	return reachable
}

func firstPart(inputFileName string) {
	defer lib.Timer("First part")()

	buttonList, err := readButtonList(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	fmt.Printf("Parsed button list %v\n", buttonList)

	reachableNumbers := findReachableNumbers(buttonList, 3)
	sumOfReachables := 0
	for _, nr := range reachableNumbers {
		sumOfReachables += nr
	}

	fmt.Printf("Sum of reachable numbers: %v\n", sumOfReachables)
}

func secondPart(inputFileName string) {
	defer lib.Timer("Second part")()

	buttonList, err := readButtonList(inputFileName)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		os.Exit(1)
	}

	reachableNumbers := findReachableNumbersBelowMax(buttonList, 10000)
	sumOfReachables := 0
	for _, nr := range reachableNumbers {
		sumOfReachables += nr
	}

	fmt.Printf("Sum of reachable numbers: %v\n", sumOfReachables)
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
