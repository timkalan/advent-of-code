package main

import (
	"fmt"
	"log"

	"github.com/timkalan/advent-of-code/2026/day01"
	"github.com/timkalan/advent-of-code/2026/utils"
)

func main() {
	lines, err := utils.ReadLines("inputs/day01.txt")
	if err != nil {
		log.Fatal(err)
	}

	part1, err := day01.Part1(lines)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(part1)

	part2, err := day01.Part2(lines)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(part2)
}
