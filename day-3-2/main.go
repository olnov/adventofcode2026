package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
		panic(e)
	}
}

func loadInputs() []string {
	input, err := os.ReadFile("test-input4.txt")
	check(err)

	contents := strings.Split(string(input), "\r\n")

	return contents
}

type coordinates struct {
	x int
	y int
}

func main() {
	treeMap := loadInputs()
	// leftVertex := coordinates{}
	// numberOfSqares := 0
	// distance := 0
	vertexCandiates := []coordinates{}
	vector := coordinates{}
	vectorFlipped := coordinates{}

	for y := range len(treeMap) {
		for x := range len(treeMap[y]) {
			if treeMap[y][x] == '#' {
				vertexCandiates = append(vertexCandiates, coordinates{x: x, y: y})
			}
		}
	}

	for v := range len(vertexCandiates) {
		if v+1 >= len(vertexCandiates) {
			break
		}
		vector = coordinates{x: vertexCandiates[v+1].x-vertexCandiates[v].x, y: vertexCandiates[v+1].y - vertexCandiates[v].y}
		vectorFlipped = coordinates{x: vertexCandiates[v+1].y - vertexCandiates[v].y, y: vertexCandiates[v+1].x-vertexCandiates[v].x }
		fmt.Println("Vector",v," = ", vector)
		fmt.Println("Flipped Vector",v," = ", vectorFlipped)
	}

	// fmt.Println("Number of squares: ", numberOfSqares)
	fmt.Println("Vertex candidates: ", vertexCandiates)
}
