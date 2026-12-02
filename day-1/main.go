package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func loadInput(filename string) []int {
	data, err := os.ReadFile(filename)
	check(err)

	contents := strings.Split(string(data), "\r\n") 
	result := []int{}

	for i := range len(contents) {
		item, err := strconv.Atoi(contents[i])
		check(err)
		result = append(result, item)
	}

	return result
}

func main() {
    input := loadInput("input.txt")
	counts := make(map[int]int)
	sortedCounts := []map[int]int{}

	for i := range len(input) {
		counts[input[i]] +=1
	}

	keys := slices.Collect(maps.Keys(counts))

	slices.SortFunc(keys, func(a,b int) int {
		return cmp.Compare(counts[b], counts[a])
	})

	for _, key := range keys {
		sortedCounts = append(sortedCounts, map[int]int{key: counts[key]})
	}

	topKeysProduct := slices.Collect(maps.Keys(sortedCounts[0]))[0]*slices.Collect(maps.Keys(sortedCounts[1]))[0]*slices.Collect(maps.Keys(sortedCounts[2]))[0]
	fmt.Println(topKeysProduct)
}