package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	//input, err := os.Open("test-input")
	input, err := os.Open("input")
	if err != nil {
		fmt.Printf("Unable to open file: %v\n", err)
		os.Exit(1)
	}

	defer input.Close()

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanLines)

	counts := make(map[int]int)
	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Printf("Unable to convert string to int: %v\n", err)
			os.Exit(1)
		}
		if _, ok := counts[n]; ok {
			counts[n]++
		} else {
			counts[n] = 1
		}
	}

	a := [2]int{0, 0}
	b := [2]int{0, 0}
	c := [2]int{0, 0}

	for k, v := range counts {
		if v > a[1] {
			a[0] = k
			a[1] = v
		} else if v > b[1] {
			b[0] = k
			b[1] = v
		} else if v > c[1] {
			c[0] = k
			c[1] = v
		}
	}

	fmt.Printf("%d times %d times %d is %d\n", a[0], b[0], c[0], a[0]*b[0]*c[0])
	//fmt.Println(counts)

	a = [2]int{math.MaxInt, math.MaxInt}
	b = [2]int{math.MaxInt, math.MaxInt}
	c = [2]int{math.MaxInt, math.MaxInt}

	for k, v := range counts {
		if v < c[1] {
			c[0] = k
			c[1] = v
		} else if v < b[1] {
			b[0] = k
			b[1] = v
		} else if v < a[1] {
			a[0] = k
			a[1] = v
		}
	}
	fmt.Printf("%d times %d times %d is %d\n", a[0], b[0], c[0], a[0]*b[0]*c[0])
	//fmt.Println(counts)

}
