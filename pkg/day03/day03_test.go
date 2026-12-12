package day03

import (
	"fmt"
	"log"
	"testing"
)

func TestPart01(t *testing.T) {

	path := "/workspaces/AoC2027/pkg/day03/test.txt"
	res := part01(path)
	if res != 1 {
		log.Fatalf("Expected: 1 - returns: %d", res)
	}
	path = "/workspaces/AoC2027/pkg/day03/test2.txt"
	res = part01(path)
	if res != 30 {
		log.Fatalf("Expected: 1 - returns: %d", res)
	}
}

func TestCreateTreeMap(t *testing.T) {
	path := "/workspaces/AoC2027/pkg/day03/test.txt"
	tm := createMap(path)
	// res := len(tm.Map)
	// if res != 4 {
	// 	log.Fatalf("Expected: 4 - returns: %d", res)
	// }
	fmt.Println(tm)
	fmt.Println(tm.Map)
	fmt.Println(tm.Dimensions)
}

func TestPart02(t *testing.T) {

	path := "/workspaces/AoC2027/pkg/day03/test.txt"
	res := part02(path)
	if res != 1 {
		log.Fatalf("Expected: 1 - returns: %d", res)
	}

}
