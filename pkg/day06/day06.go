package day06

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadFile(path string, ch chan string, done chan string) {
	defer func() { done <- "done" }()
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		ch <- line
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
}

func processLine(g map[int][]int, line string) {
	b, a, ok := strings.Cut(line, "-")
	if !ok {
		return
	}
	bi, err := strconv.Atoi(b)
	if err != nil {
		panic(err)
	}
	for _, aa := range strings.Split(a, ",") {

		ai, err := strconv.Atoi(aa)
		if err != nil {
			panic(err)
		}

		g[bi] = append(g[bi], ai)
		g[ai] = append(g[ai], bi)

	}

}

func createGraph(path string) map[int][]int {
	ch := make(chan string)
	defer close(ch)
	done := make(chan string)
	defer close(done)
	go ReadFile(path, ch, done)

	graph := make(map[int][]int)

	for {
		select {
		case line := <-ch:
			{

				processLine(graph, line)
			}
		case <-done:
			{

				return graph
			}
		}
	}
}

func part01(path string) int {

	graph := createGraph(path)
	fmt.Println(graph[1])
	distance := make(map[int]int)

	var current []int

	for k, v := range graph {
		if len(v) == 2 {
			current = append(current, k)
		}
	}
	var depth int
	for i := 0; len(current) > 0; i++ {
		next := make(map[int]bool)
		for _, c := range current {
			if _, ok := distance[c]; !ok {
				distance[c] = i
				for _, n := range graph[c] {
					if _, ok := distance[n]; !ok {
						next[n] = true
					}
				}
			}
		}

		current = make([]int, 0)

		for k := range next {
			current = append(current, k)
		}
		depth++
	}
	for k, v := range distance {
		if v == depth-1 {
			return k
		}
	}
	return 0
}

func bfs(graph map[int][]int, start []int) map[int]int {
	distance := make(map[int]int)

	current := start

	for i := 0; len(current) > 0; i++ {
		next := make(map[int]bool)
		for _, c := range current {
			if _, ok := distance[c]; !ok {
				distance[c] = i
				for _, n := range graph[c] {
					if _, ok := distance[n]; !ok {
						next[n] = true
					}
				}
			}
		}

		current = make([]int, 0)

		for k := range next {
			current = append(current, k)
		}

	}
	return distance
}

type Coords struct {
	X int
	Y int
}

func manhattanEdge(center Coords, distance int) map[Coords]bool {
	if distance == -1 {
		panic("Distance is negative")
	}
	cm := make(map[Coords]bool)
	x, y := center.X, center.Y

	if distance == 0 {
		cm[center] = true
		return cm
	}
	for i := 0; i < distance; i++ {
		cm[Coords{x + distance - i, y + i}] = true
		cm[Coords{x - distance + i, y - i}] = true
		cm[Coords{x - i, y + distance - i}] = true
		cm[Coords{x + i, y - distance + i}] = true
	}
	return cm
}
func getManhattanDistance(g map[int][]int, id, target int) int {
	current := map[int]bool{id: true}
	visited := map[int]bool{id: true}
	for dist := 0; len(current) > 0; dist++ {

		next := make(map[int]bool)
		for c := range current {
			if c == target {
				return dist
			}

			for _, k := range g[c] {
				if !visited[k] {
					visited[k] = true
					next[k] = true
				}

			}

		}
		current = next
	}
	return -1
}
func part02(path string) {
	graph := createGraph(path)
	target := 2026

	centers := map[int]Coords{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}
	boundaries := make(map[int]map[Coords]bool)
	distances := make(map[int]map[int]int)
	targetDistances := make([]int, 3)
	for i := 1; i < 4; i++ {
		distances[i] = bfs(graph, []int{i})
		distance := getManhattanDistance(graph, i, target)
		boundaries[i] = manhattanEdge(centers[i], distance)
		targetDistances[i-1] = distances[i][target]
		fmt.Println(distance)
	}
	fmt.Println(targetDistances)

	pointCandidates := make([]int, 0)
	for k := range distances[1] {
		if distances[1][k] != targetDistances[0] {
			continue
		}
		if distances[2][k] != targetDistances[1] {
			continue
		}
		if distances[3][k] != targetDistances[2] {
			continue
		}
		pointCandidates = append(pointCandidates, k)
	}

	candidateDistances := make(map[int]int)
	for _, c := range pointCandidates {
		candidateDistances[c] = getManhattanDistance(graph, c, 2026)
	}

	fmt.Println(pointCandidates)
	fmt.Println(candidateDistances)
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
func Day06() {
	path := "/workspaces/AoC2027/pkg/day06/data.txt"
	res1 := part01(path)
	fmt.Println(res1)
	part02(path)
	// res2 := part02(path)
	// fmt.Println(res2)
}
