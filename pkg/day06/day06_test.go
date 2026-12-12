package day06

import (
	"fmt"
	"log"
	"testing"
)

func TestPart01(t *testing.T) {
	path := "/workspaces/AoC2027/pkg/day06/test.txt"
	res1 := part01(path)
	fmt.Println(res1)
	expected := 6
	if expected != res1 {
		log.Fatalf("Expected: %d, recieved: %d", expected, res1)
	}
}

func TestManhattanEdge(t *testing.T) {
	center := Coords{}
	distance := 1
	fmt.Println(manhattanEdge(center, distance))
	distance = 2
	fmt.Println(manhattanEdge(center, distance))
	distance = 3
	fmt.Println(manhattanEdge(center, distance))
	distance = 4
	fmt.Println(manhattanEdge(center, distance))
}

func TestPart02(t *testing.T) {
	path := "/workspaces/AoC2027/pkg/day06/test.txt"
	graph := createGraph(path)
	target := 7
	centers := map[int]Coords{1: {11, 20}, 2: {10, 22}, 3: {12, 20}}
	boundaries := make(map[int]map[Coords]bool)

	for i := 1; i < 4; i++ {
		distance := getManhattanDistance(graph, i, target)
		boundaries[i] = manhattanEdge(centers[i], distance)
		fmt.Println(distance)
	}
	// fmt.Println(boundaries)
	for k := range boundaries[1] {
		// fmt.Println(k)
		_, ok1 := boundaries[2][k]
		// fmt.Println(boundaries[2][k])
		_, ok2 := boundaries[3][k]
		if ok1 && ok2 {
			fmt.Println(k)
		}
	}
}
