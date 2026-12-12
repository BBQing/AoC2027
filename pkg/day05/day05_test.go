package day05

import (
	"log"
	"testing"
)

func TestOctet(t *testing.T) {
	val := 123
	expected := 173
	val = octet(val)
	if val != expected {
		log.Fatalf("Expected: %d, result: %d", expected, val)
	}
	val = octet(val)
	expected = 255
	if val != expected {
		log.Fatalf("Expected: %d, result: %d", expected, val)
	}
}

func TestConvert(t *testing.T) {
	par := "1->9"
	c := convert(par)
	val := c(81)
	expected := 89
	if val != expected {
		log.Fatalf("Expected: %d, result: %d", expected, val)
	}
}

func TestPart01(t *testing.T) {
	path := "/workspaces/AoC2027/pkg/day05/test.txt"
	res := part01(path)

	expected := 4268
	if expected != res {
		log.Fatalf("Expected: %d, recieved: %d", expected, res)
	}
}

func TestPart02(t *testing.T) {
	path := "/workspaces/AoC2027/pkg/day05/test.txt"
	res := part02(path)

	expected := 35332647
	if expected != res {
		log.Fatalf("Expected: %d, recieved: %d", expected, res)
	}
}
