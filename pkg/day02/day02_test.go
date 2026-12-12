package day02

import (
	"fmt"
	"testing"
)

func TestReadFile(t *testing.T) {
	pr := ReadFile("/workspaces/AoC2027/pkg/day02/test.txt")
	expected := "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"

	if pr != expected {
		panic("different")
	}
}

func TestPart01(t *testing.T) {
	var pr string
	var expected int
	var res int
	pr = "roygbv"
	expected = 11
	res = part01(pr)
	if expected != res {
		fmt.Printf("different: expected %d result: %d", expected, res)
		panic("different")
	}
	pr = "vbgyor"
	expected = 30
	res = part01(pr)
	if expected != res {
		fmt.Printf("different: expected %d result: %d", expected, res)
		panic("different")
	}
	pr = "vvvvvv"
	expected = 35
	res = part01(pr)
	if expected != res {
		fmt.Printf("different: expected %d result: %d", expected, res)
		panic("different")
	}
}

func TestPart02(t *testing.T) {
	var pr string
	var expected int
	var res int
	pr = "rybryb"
	expected = 32
	res = part02(pr)
	if expected != res {
		fmt.Printf("different: expected %d result: %d", expected, res)
		panic("different")
	}
	pr = "rrbbyy"
	expected = 32
	res = part02(pr)
	if expected != res {
		fmt.Printf("different: expected %d result: %d", expected, res)
		panic("different")
	}
	pr = "vrvbvg"
	expected = 33
	res = part02(pr)
	if expected != res {
		fmt.Printf("different: expected %d result: %d", expected, res)
		panic("different")
	}
	pr = "groovyyoyo"
	expected = 55
	res = part02(pr)
	if expected != res {
		fmt.Printf("different: expected %d result: %d", expected, res)
		panic("different")
	}
	pr = "roygbvroygbvroygbv"
	expected = 103
	res = part02(pr)
	if expected != res {
		fmt.Printf("different: expected %d result: %d", expected, res)
		panic("different")
	}
}
