package day05

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var Mult = regexp.MustCompile(`\*(\d+)`)
var Divide = regexp.MustCompile(`/(\d+)`)
var Convert = regexp.MustCompile(`(\d+)->(\d+)`)

type ProcessPredicate func(*Gateway, Message) bool

type Gateway struct {
	Map      map[int]int
	Workers  []Worker
	Inc      chan Message
	Inflight *sync.WaitGroup
	ProcessPredicate
}

func (g *Gateway) send(msg Message) {
	for _, worker := range g.Workers {

		go func(msg Message) { worker.Inc <- msg }(msg)
	}
}

func Part01ProcessPredicate(g *Gateway, msg Message) bool {
	v, ok := g.Map[msg.Value]
	if (ok && msg.Ops < v) || (!ok && msg.Ops <= 3) {

		return true
	} else {
		return false
	}

}
func Part02ProcessPredicate(g *Gateway, msg Message) bool {
	if msg.Value >= 10000 {
		return false
	}
	v, ok := g.Map[msg.Value]
	if ok && msg.Ops >= v {

		return false
	} else {
		return true
	}

}
func (g *Gateway) Receive() {
	var sendMsg bool
	for msg := range g.Inc {
		sendMsg = g.ProcessPredicate(g, msg)
		if sendMsg {
			g.Map[msg.Value] = msg.Ops
			g.Inflight.Add(len(g.Workers))
			g.send(msg)
		}
		g.Inflight.Done()

	}
}

func (g *Gateway) init() {
	defer close(g.Inc)
	g.Receive()
}

type Message struct {
	Value int
	Ops   int
}

func Default() Message {
	return Message{0, 3}
}

type Worker struct {
	Op      WorkerFunction
	Inc     chan Message
	Gateway chan Message
}

func (w Worker) Receive() {
	for msg := range w.Inc {
		go func() { w.Gateway <- Message{w.Op(msg.Value), msg.Ops + 1} }()
	}
}

func ReadFile(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	fields := strings.Fields(string(data))
	for _, s := range fields {
		s = strings.Trim(s, "[]")
	}
	return fields
}

type WorkerFunction func(int) int

func createConvertFunction(a, b int) WorkerFunction {
	return func(val int) int {
		exp := 1
		res := 0

		for {
			num := val % 10
			if num == a {
				res += exp * b
			} else {
				res += exp * num
			}
			exp *= 10
			val /= 10

			if val == 0 {
				return res
			}
		}
	}
}

func backspace(val int) int {
	return val / 10
}

func octet(val int) int {
	var octDigits []int

	for {
		od := val & 7

		octDigits = append(octDigits, od)
		val /= 8
		if val == 0 {
			break
		}
	}
	exp := 1
	num := 0
	for _, i := range octDigits {
		num += exp * i
		exp *= 10
	}
	return num

}

func convert(par string) WorkerFunction {
	m := Convert.FindStringSubmatch(par)
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	return createConvertFunction(a, b)
}

func createWorkerFunction(par string) WorkerFunction {
	par = strings.Trim(par, "[]")
	switch {
	case par == "bksp":
		{
			return backspace
		}
	case par == "oct":
		{
			{
				return octet
			}
		}

	case Convert.MatchString(par):
		{
			return convert(par)
		}
	case Mult.MatchString(par):
		{
			m := Mult.FindStringSubmatch(par)
			a, _ := strconv.Atoi(m[1])
			return func(val int) int { return val * a }
		}
	case Divide.MatchString(par):
		{
			m := Divide.FindStringSubmatch(par)
			a, _ := strconv.Atoi(m[1])
			return func(val int) int { return val / a }
		}
	default:
		{
			a, _ := strconv.Atoi(par)
			return func(val int) int { return val*10 + a }
		}
	}
}
func run(path string, pp ProcessPredicate) int {
	fields := ReadFile(path)
	gatewayChannel := make(chan Message)
	var wgWorkers sync.WaitGroup
	var inflight sync.WaitGroup
	var workers []Worker

	for _, f := range fields {
		worker := Worker{Op: createWorkerFunction(f), Inc: make(chan Message), Gateway: gatewayChannel}
		workers = append(workers, worker)
		wgWorkers.Add(1)
		go func() {
			defer wgWorkers.Done()
			worker.Receive()

		}()
	}

	gateway := Gateway{Map: make(map[int]int), Workers: workers, Inc: gatewayChannel, Inflight: &inflight, ProcessPredicate: pp}
	go gateway.init()

	msg := Message{0, 0}
	inflight.Add(1)
	gateway.Inc <- msg

	inflight.Wait()
	for _, worker := range workers {
		close(worker.Inc)
	}
	wgWorkers.Wait()

	total := 0
	for k := range gateway.Map {
		total += k
	}

	return total
}
func part01(path string) int {
	return run(path, Part01ProcessPredicate)
}
func part02(path string) int {
	return run(path, Part02ProcessPredicate)
}
func Day05() {
	path := "/workspaces/AoC2027/pkg/day05/data.txt"
	res1 := part01(path)
	fmt.Println(res1)

	res2 := part02(path)
	fmt.Println(res2)
}
