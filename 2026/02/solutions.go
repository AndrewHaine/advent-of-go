package main

import (
	"andrewhaine/advent-of-go/util/aoc"
	"cmp"
	"slices"
	"strconv"
	"strings"

	_ "embed"
)

//go:embed input.txt
var input string
var template = "roygbv"

func main() {
	part := aoc.PartFlag()

	if part == 1 {
		aoc.PrintSolution(part1(input))
	} else {
		aoc.PrintSolution(part2(input))
	}
}

func part1(partInput string) string {
	parsed := aoc.ParseInput(partInput)
	count := countSteps(parsed)

	return strconv.Itoa(count)
}

func part2(partInput string) string {
	parsed := aoc.ParseInput(partInput)
	instructions := append([]rune{rune(template[0])}, []rune(parsed)...)

	slices.SortFunc(instructions, func(a rune, b rune) int {
		lastIndexRune := func(haystack string, needle rune) int {
			return strings.LastIndexFunc(haystack, func(r2 rune) bool {
				return r2 == needle
			})
		}

		cheatyTemplate := template + string(template[0])
		return cmp.Compare(lastIndexRune(cheatyTemplate, b), lastIndexRune(cheatyTemplate, a))
	})

	count := countSteps(string(instructions[1:]))

	return strconv.Itoa(count)
}

func calculateDistance(curr rune, instruction rune) int {
	currIndex := strings.IndexRune(template, curr)
	instructionIndex := strings.IndexRune(template, instruction)

	if instructionIndex > currIndex {
		return instructionIndex - currIndex
	} else if instructionIndex < currIndex {
		return len(template) - currIndex + instructionIndex
	}

	return len(template)
}

func countSteps(instructions string) int {
	curr := rune(template[0])
	count := 0

	for _, instruction := range instructions {
		count += calculateDistance(curr, instruction)
		curr = instruction
	}

	return count
}
