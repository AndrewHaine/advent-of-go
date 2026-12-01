package main

import (
	"andrewhaine/advent-of-go/util/aoc"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	_ "embed"
)

//go:embed input.txt
var input string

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
	rows := parseInputToRows(parsed, false)

	lastRow := rows[len(rows)-1]

	tot := 0

	for i, operator := range lastRow {
		colTot, _ := strconv.Atoi(rows[0][i])

		for _, row := range rows[1 : len(rows)-1] {
			rowVal, _ := strconv.Atoi(row[i])

			if operator == "*" {
				colTot *= rowVal
			} else {
				colTot += rowVal
			}
		}

		tot += colTot
	}

	return strconv.Itoa(tot)
}

func part2(partInput string) string {
	parsed := aoc.ParseInput(partInput)
	rows := parseInputToRows(parsed, true)

	lastRowIndex := len(rows) - 1
	lastRow := rows[lastRowIndex]

	tot := 0

	for i, _ := range lastRow {
		numberLens := []int{}

		for _, row := range rows[:lastRowIndex] {
			numberLens = append(numberLens, len(row[i]))
		}

		maxNumberLen := slices.Max(numberLens)

		colNumbers := []int{}

		for charIndexRaw := range maxNumberLen {
			charIndex := maxNumberLen - charIndexRaw
			colNumberDigits := []byte{}
			for _, row := range rows[:lastRowIndex] {
				rowVal := row[i]
				if len(rowVal) >= charIndex {
					colNumberDigits = append(colNumberDigits, rowVal[maxNumberLen-charIndexRaw-1])
				}
			}
			colNumber, _ := strconv.Atoi(string(colNumberDigits))
			colNumbers = append(colNumbers, colNumber)
		}

		fmt.Println(colNumbers)
	}

	return strconv.Itoa(tot)
}

func parseInputToRows(input string, includeSpaces bool) [][]string {
	rawRows := strings.Split(input, "\n")
	rows := [][]string{}

	if !includeSpaces {
		rowRegex := regexp.MustCompile(`(\d+|\*|\+)`)
		for _, rawRow := range rawRows {
			matches := rowRegex.FindAllString(rawRow, -1)
			rows = append(rows, matches)
		}

		return rows
	}

	for _, rawRow := range rawRows {
		rows = append(rows, strings.Split(rawRow, " "))
	}

	return rows
}
