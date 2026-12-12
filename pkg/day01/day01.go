package day01

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func ReadData(path string) []int {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	var numbers []int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, num)

	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return numbers
}

func part(data []int, c int, f func(counter map[int]int, keys []int) func(i, j int) bool) int {
	counter := make(map[int]int)
	for _, j := range data {

		counter[j]++
	}
	keys := slices.Collect(maps.Keys(counter))
	sort.Slice(keys, f(counter, keys))
	result := 1

	for i := range c {

		result *= keys[i]
	}
	return result
}
func ReadData2(path string, ch chan int, done chan<- string) {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	defer func() { done <- "done" }()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)

		}
		ch <- num

	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

}
func part2(path string, c int, f func(counter map[int]int, keys []int) func(i, j int) bool) int {
	ch := make(chan int)
	defer close(ch)

	done := make(chan string)
	defer close(done)

	counter := make(map[int]int)
	go ReadData2(path, ch, done)
	for {
		select {
		case j := <-ch:
			counter[j]++
		case <-done:
			keys := slices.Collect(maps.Keys(counter))
			sort.Slice(keys, f(counter, keys))
			result := 1

			for i := range c {

				result *= keys[i]
			}
			return result

		}

	}

}

func Part01(data []int) int {

	result := part(data, 3, func(counter map[int]int, keys []int) func(i, j int) bool {
		return func(i, j int) bool { return counter[keys[i]] > counter[keys[j]] }
	})
	return result
}

func Part012(path string) int {

	result := part2(path, 3, func(counter map[int]int, keys []int) func(i, j int) bool {
		return func(i, j int) bool { return counter[keys[i]] > counter[keys[j]] }
	})
	return result
}
func Part02(data []int) int {

	result := part(data, 3, func(counter map[int]int, keys []int) func(i, j int) bool {
		return func(i, j int) bool { return counter[keys[i]] < counter[keys[j]] }
	})
	return result
}
func Part022(path string) int {

	result := part2(path, 3, func(counter map[int]int, keys []int) func(i, j int) bool {
		return func(i, j int) bool { return counter[keys[i]] < counter[keys[j]] }
	})
	return result
}
func Day01() {
	path := "/workspaces/AoC2027/pkg/day01/data.txt"
	data := ReadData(path)
	res1 := Part01(data)
	fmt.Println(res1)
	res2 := Part02(data)
	fmt.Println(res2)
	res3 := Part012(path)
	fmt.Println(res3)
	res4 := Part022(path)
	fmt.Println(res4)
}
