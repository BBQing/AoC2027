package day04

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Part01ReadFile(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var vs []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		vs = append(vs, line)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return vs
}

func Part02ReadFile(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	s := strings.NewReplacer("\n", "", "\r", "").Replace(string(data))
	return []string{s}
}

func SearchSize(barcode []rune) int {
	size := len(barcode)
	var r rune
Size:
	for i := 1; i <= size; i++ {
		matches := make(map[int]rune)

		for j := range i {
			for k := j; k < size; k += i {
				r = barcode[k]
				switch r {
				case '?':
					{
						continue
					}
				default:
					v, ok := matches[j]
					if !ok {
						matches[j] = r
					} else {
						if v == r {
							continue
						} else {
							continue Size
						}
					}
				}
			}
		}
		return i
	}
	return size
}

func part(path string, reader func(string) []string) int {
	barcodes := reader(path)

	total := 0

	for _, barcode := range barcodes {
		total += SearchSize([]rune(barcode))
	}
	return total
}

func Day04() {
	path := "/workspaces/AoC2027/pkg/day04/data.txt"
	res1 := part(path, Part01ReadFile)
	fmt.Println(res1)
	res2 := part(path, Part02ReadFile)
	fmt.Println(res2)

}
