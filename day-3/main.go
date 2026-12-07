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
	input, err := os.ReadFile("input.txt")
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
	leftVertex := coordinates{}
	numberOfSqares := 0
	distance := 0

	for y := range len(treeMap) {
		for x := range len(treeMap[y]) {
			if treeMap[y][x] == '#' {
				leftVertex = coordinates{x: x, y: y}
				for k := x + 1; k < len(treeMap[y]); k++ {
					if treeMap[y][k] == '#' {
						distance = k - x
						if leftVertex.y + distance >= len(treeMap) {
							continue
						}
						if treeMap[leftVertex.y+distance][leftVertex.x] == '#' && treeMap[leftVertex.y+distance][k] == '#' {
							numberOfSqares++
						} 
					}
				}
			}
		}
	}

	fmt.Println("Number of squares: ", numberOfSqares)
}
