package day02

import (
	"fmt"
	"os"
	"strings"
)

func ReadFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	program := strings.TrimSpace(string(data))

	return program

}

var m = map[rune]int{'r': 0, 'o': 1, 'g': 3, 'y': 2, 'b': 4, 'v': 5}

func part01(program string) int {
	total := 0
	state := 0
	var steps int
	for _, c := range program {
		v := m[c]
		if v == state {
			total += 6
		} else {
			steps = ((v-state)%6 + 6) % 6
			state = v
			total += steps
		}

	}
	return total

}

func Part01(path string) int {
	program := ReadFile(path)
	res := part01(program)
	return res
}

func part02(program string) int {

	state := 0
	total := 0

	counter := make(map[int]int)
	for _, c := range program {
		v := m[c]
		counter[v]++
	}
	var target int
	for i := range 6 {
		target = (6 - i) % 6
		total += counter[target] * 6

		if counter[target] != 0 {
			if state != target {
				total -= (6 + state - target) % 6
			}
			state = target
		}
	}
	return total
}

func Part02(path string) int {
	program := ReadFile(path)
	res := part02(program)
	return res
}

func Day02() {
	path := "/workspaces/AoC2027/pkg/day02/data.txt"
	res1 := Part01(path)
	fmt.Println(res1)
	res2 := Part02(path)
	fmt.Println(res2)
	fmt.Println("Day02")
}
