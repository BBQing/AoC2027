package day03

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

type Vec struct {
	R, C int
}

func (v Vec) rot() Vec {
	return Vec{-v.C, v.R}
}

type Dimensions struct {
	Row   int
	Width int
}
type Coords struct {
	Row int
	Col int
}

func (c Coords) add(v Vec) Coords {
	return Coords{c.Row + v.R, c.Col + v.C}
}

type Message struct {
	Source Coords
	Turns  int
	Step   Vec
}
type Tree struct {
	Coords
	Inc     chan Message
	Squares int
}

func (t *Tree) Send(tm *TreeMap, steps func(*Tree, *TreeMap) []Vec) {

	for _, v := range steps(t, tm) {
		tm.send(t, Message{Source: t.Coords, Turns: 4, Step: v})
	}
}

func part01Send(t *Tree, tm *TreeMap) []Vec {
	var vs []Vec
	for d := 1; d < min(tm.Row-t.Row, tm.Width-t.Col); d++ {
		vs = append(vs, Vec{d, 0})
	}
	return vs
}

func part02Send(t *Tree, tm *TreeMap) []Vec {
	var vs []Vec
	for _, o := range tm.Map {
		x, y := o.Row-t.Row, o.Col-t.Col
		if (x+y)%2 != 0 {
			continue
		}
		a, b := (x+y)/2, (y-x)/2
		if a > 0 && b >= 0 {
			vs = append(vs, Vec{a, b})
		}
	}
	return vs
}

func (t *Tree) Receive(tm *TreeMap) {
	var target Coords
	for m := range t.Inc {

		switch m.Turns {
		case 4:
			{
				target = m.Source.add(m.Step).add(m.Step.rot())

			}
		case 3:
			{
				target = m.Source.add(m.Step)

			}
		case 2:
			{
				target = m.Source.add(m.Step.rot())

			}
		case 1:
			{
				target = m.Source

			}
		case 0:
			{

				t.Squares++
				tm.inflight.Done()
				continue
			}

		}
		if k, exists := tm.Map[target]; exists {
			tm.forward(k, Message{m.Source, m.Turns - 1, m.Step})
		} else {
			tm.inflight.Done()
		}
	}

}

type TreeMap struct {
	Map map[Coords]*Tree
	Dimensions
	inflight sync.WaitGroup
}

func (tm *TreeMap) send(t *Tree, m Message) {
	tm.inflight.Add(1)
	go func() { t.Inc <- m }()

}

func (tm *TreeMap) forward(t *Tree, m Message) {
	go func() { t.Inc <- m }()
}

func NewCoords(row, col int) Coords {
	return Coords{row, col}
}

func ReadFile(path string, ch chan Coords, done chan<- string, dimensions chan Dimensions) {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	defer func() { done <- "done" }()
	scanner := bufio.NewScanner(file)
	row := 0
	width := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		width = len(line)
		for col, c := range line {
			if c == '#' {
				ch <- NewCoords(row, col)
			}

		}
		row++

	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	dimensions <- Dimensions{Row: row, Width: width}

}

func createMap(path string) *TreeMap {
	ch := make(chan Coords)
	defer close(ch)
	done := make(chan string)
	defer close(done)
	dimensions := make(chan Dimensions)
	defer close(dimensions)
	treeMap := make(map[Coords]*Tree)
	go ReadFile(path, ch, done, dimensions)
	var size Dimensions
	for {
		select {
		case c := <-ch:
			{
				treeMap[c] = &Tree{Coords: c, Inc: make(chan Message), Squares: 0}
			}
		case d := <-dimensions:
			{
				size = d
			}
		case <-done:
			return &TreeMap{Map: treeMap, Dimensions: size}
		}
	}

}
func part01(path string) int {
	treeMap := createMap(path)
	var receivers sync.WaitGroup
	for _, v := range treeMap.Map {
		receivers.Add(1)
		go func() {
			defer receivers.Done()
			v.Receive(treeMap)
		}()

	}

	for _, v := range treeMap.Map {
		v.Send(treeMap, part01Send)

	}
	treeMap.inflight.Wait()
	for _, t := range treeMap.Map {
		close(t.Inc)
	}
	receivers.Wait()
	total := 0
	for _, t := range treeMap.Map {
		total += t.Squares
	}
	return total
}

func part02(path string) int {
	treeMap := createMap(path)
	var receivers sync.WaitGroup
	for _, v := range treeMap.Map {
		receivers.Go(func() { v.Receive(treeMap) })

	}

	for _, v := range treeMap.Map {
		v.Send(treeMap, part02Send)

	}
	treeMap.inflight.Wait()
	for _, t := range treeMap.Map {
		close(t.Inc)
	}
	receivers.Wait()
	total := 0
	for _, t := range treeMap.Map {
		total += t.Squares
	}
	return total
}
func Day03() {
	path := "/workspaces/AoC2027/pkg/day03/data.txt"
	res1 := part01(path)
	fmt.Println(res1)
	res2 := part02(path)
	fmt.Println(res2)
}
