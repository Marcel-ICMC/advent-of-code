package main

import (
	"fmt"
	"log"

	"github.com/Marcel-ICMC/advent-of-code/go/fetcher"
)

func part1(input string) int { return 0 }
func part2(input string) int { return 0 }

func main() {
	input, err := fetcher.Fetch(2026, 1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(part1(input))
	fmt.Println(part2(input))
}
