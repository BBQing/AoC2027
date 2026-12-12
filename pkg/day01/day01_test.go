package day01

import (
	"log"
	"testing"
)

func testData() []int {

	return ReadData("/workspaces/AoC2027/pkg/day01/test.txt")

}

var data = testData()

func TestReadData(t *testing.T) {
	expected := 57
	result := data[0]

	if expected != result {
		log.Fatalf("expectd not equal result: %d expected, %d result", expected, result)
	}
}
func TestPart01(t *testing.T) {
	expected := 186276
	result := Part01(data)

	if expected != result {
		log.Fatalf("expectd not equal result: %d expected, %d result", expected, result)
	}

}

func TestPart02(t *testing.T) {
	expected := 193050
	result := Part02(data)

	if expected != result {
		log.Fatalf("expectd not equal result: %d expected, %d result", expected, result)
	}

}
