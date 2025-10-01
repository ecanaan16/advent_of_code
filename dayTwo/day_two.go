package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func increase(checkReport []interface{}) bool {
	for i := 0; i < len(checkReport)-1; i++ {
		diff := checkReport[i+1] - checkReport[i]
		if diff <= 1 || diff >= 3 {
			return false
		}
	}
	return true
}

func decrease(checkReport []int) bool {
	for i := 0; i < len(checkReport)-1; i++ {
		diff := checkReport[i] - checkReport[i+1]
		if diff <= 1 || diff >= 3 {
			return false
		}
	}
	return true
}

func checkSafety(report []interface{}) bool {

	if report[0] > report[1] {
		increase(report)
	} else if report[1] > report[0] {
		decrease(report)
	} else {
		return false
	}
	return true
}

func main() {

	input_file, error := os.ReadFile("input2a.txt")
	if error != nil {

		fmt.Fprint(os.Stderr, "Error reading input2a.txt", error)
		os.Exit(1)
	}

	lines := strings.Split(strings.TrimSpace(string(input_file)), "\n")
	count := 0
	for _, line := range lines {

		parts := strings.Fields(line)
		for _, nums := range parts{
			broken_down = strings.Fields(nums)
		}
		

	}
}


