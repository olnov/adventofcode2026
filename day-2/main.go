package main

import (
	"fmt"
	"log"
	"os"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
		panic(e)
	}
}

func loadProgram() string {
	program, err := os.ReadFile("robot-program.txt")
	check(err)

	return string(program)
}

func main() {
	waypoints := "roygbv"
	robotProgram := loadProgram()
	position := 0

	for i := range len(robotProgram) {
		for {
			position++
			if robotProgram[i] == waypoints[position%len(waypoints)] {
				break
			}
		}
	}

	fmt.Println(position)

}
