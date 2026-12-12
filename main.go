package main

import (
	"flag"
	"fmt"

	"example.com/aoc2027/pkg/day01"
	"example.com/aoc2027/pkg/day02"
	"example.com/aoc2027/pkg/day03"
	"example.com/aoc2027/pkg/day04"
	"example.com/aoc2027/pkg/day05"
	"example.com/aoc2027/pkg/day06"
)

func main() {
	day := flag.Int("day", 1, "Day")

	flag.Parse()

	switch *day {
	case 1:
		day01.Day01()
	case 2:
		day02.Day02()
	case 3:
		day03.Day03()
	case 4:
		day04.Day04()
	case 5:
		day05.Day05()
	case 6:
		day06.Day06()
	default:
		fmt.Println("Unknown day")
	}
}
