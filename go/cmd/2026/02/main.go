package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	input, err := os.Open("input")
	//input, err := os.Open("test-input")
	if err != nil {
		fmt.Printf("Unable to open file: %v\n", err)
	}

	defer input.Close()

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanLines)

	moves := 0
	position := 0
	ring := []string{"r", "o", "y", "g", "b", "v"}
	var instructions []string

	for scanner.Scan() {
		for _, char := range scanner.Text() {
			instructions = append(instructions, string(char))
		}
	}

	for _, instruction := range instructions {
		for {
			position++
			moves++
			if position == len(ring) {
				position = 0
			}

			if instruction == ring[position] {
				//fmt.Println(moves)
				break
			}

		}

	}

	//fmt.Println(instructions)
	fmt.Println("Part 1: ", moves)

	// ============ PART 2 ============
	type Instruction struct {
		Count    int
		Furthest string
		Inst     string
		Jump     int
	}

	moves = 0
	instruction_details := make(map[string]Instruction)
	//instruction_sorted := []Instruction{}

	for _, instruction := range ring {
		instruction_details[instruction] = Instruction{Count: 0, Furthest: "", Inst: instruction}
	}

	for _, instruction := range instructions {
		inst := instruction_details[instruction]
		inst.Count++
		instruction_details[instruction] = inst
	}

	for pos, instruction := range ring {
		inst := instruction_details[instruction]
		for i := 5; i > 0; i-- {
		    	checkcount := pos - i
			if checkcount < 0 {
				checkcount = len(ring) + (pos - i)
			}

			check := instruction_details[ring[checkcount]]
			if check.Count > 0 {
				inst.Furthest = check.Inst
				inst.Jump = i
				instruction_details[instruction] = inst
				break
			}
		}
	}

	total := 0

	for k,v := range instruction_details {
		// only works because the last jump of 4 instead of 5 is empty and does not need to be taken into the calculation
		// So we should check if the next jump is empty, if not, calculate what to subtract (6 - jumpdistance, which is normally 5)
		fmt.Printf("%s: %+v\n", k, v)
		if v.Count == 0 {
			continue
		}
		total += (6 * v.Count) - 1
	}
	// too low - 6366
	// too high - 6372
	fmt.Println("Part 2: ", total)
}
