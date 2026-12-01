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
	ids := strings.Split(parsed, "\n")

	sorted := sortedIds(ids)
	product := calculateProduct(sorted[:3])

	return strconv.Itoa(product)
}

func part2(partInput string) string {
	parsed := aoc.ParseInput(partInput)
	ids := strings.Split(parsed, "\n")

	sorted := sortedIds(ids)
	slices.Reverse(sorted)
	product := calculateProduct(sorted[:3])

	return strconv.Itoa(product)
}

func sortedIds(ids []string) []string {
	frequencyTable := map[string]int{}
	keys := []string{}

	for _, item := range ids {
		if count, ok := frequencyTable[item]; ok {
			frequencyTable[item] = count + 1
			continue
		}

		keys = append(keys, item)
		frequencyTable[item] = 1
	}

	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(frequencyTable[b], frequencyTable[a])
	})

	return keys
}

func calculateProduct(ids []string) int {
	product := 1

	for _, key := range ids {
		val, _ := strconv.Atoi(key)
		product = product * val
	}

	return product
}
