package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	input, err := os.Open("input")
	if err != nil {
		fmt.Printf("Unable to open file: %v\n", err)
	}

	defer input.Close()

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanLines)

	for scanner.Scan() {
		// CODE GOES HERE
	}

}
