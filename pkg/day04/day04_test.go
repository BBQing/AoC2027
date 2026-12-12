package day04

import (
	"log"
	"testing"
)

func TestSearchSize(t *testing.T) {
	var barcode string
	var expected, res int
	barcode = "rgbrgbrgbr"

	res = SearchSize([]rune(barcode))
	expected = 3
	if res != expected {
		log.Fatalf("Expected: %d, result: %d", expected, res)
	}

	barcode = "?rv"

	res = SearchSize([]rune(barcode))
	expected = 2
	if res != expected {
		log.Fatalf("Expected: %d, result: %d", expected, res)
	}

	barcode = "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r"
	res = SearchSize([]rune(barcode))
	expected = 16
	if res != expected {
		log.Fatalf("Expected: %d, result: %d", expected, res)
	}
}

func BenchmarkPart02(b *testing.B) {
	for i := 0; i < b.N; i++ {
		part("data.txt", Part02ReadFile)
	}
}
