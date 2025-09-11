package main

/*
tells compiler that file is part of executable program
not a shared lib
*/

/*
fmt for printing
os for file reading
strconv to convert string to int
strings to manipulate strings
*/

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// converts and returns the data from either the left
// or right into an int
func asciiToInt(selectedParts string) int {
	num, err := strconv.Atoi(selectedParts)
	if err != nil {

		//panic automatically ends code with an error
		//panic(err)
		//or gracefully end program
		//stderr is the special writer that represents the programs standard error
		//stream or where errors are printed
		//Fprint lets you choose a custom writer like stderr
		fmt.Fprint(os.Stderr, "Error converting string to int", err)

		//end program
		os.Exit(1)
	}
	return num
}

// takes the input file from AoC and seperates the data
// into the one slice with the all the left side data
// and another slice with all the right side data
func fileInterp(input_file []byte, left *[]int, right *[]int) {

	//first converts byte data into a string
	//trimspace removes trailing whitespace
	//split splits teh string into a slice of strings with the \n
	lines := strings.Split(strings.TrimSpace(string(input_file)), "\n")

	for _, line := range lines {

		//fields splkts a string into a slice of substring whenever there is a whitespace
		parts := strings.Fields(line)

		num1 := asciiToInt(parts[0])
		*left = append(*left, num1)

		num2 := asciiToInt(parts[1])
		*right = append(*right, num2)

	}

}

// takes unsorted list to sort
// insertion sort alg since slices are small
// sorted and unsorted sublists
// inserts pointed value where it falls inbetween
func insertionSort(unsortedList []int) {
	for i := 1; i < len(unsortedList); i++ {

		if unsortedList[i] < unsortedList[i-1] {
			k := 0

			for j := 0; j < i; j++ {
				if unsortedList[i] < unsortedList[j] {
					k = unsortedList[j]
					unsortedList[j] = unsortedList[i]
					unsortedList[i] = k
				}
			}
		}
	}
}

/*
* is used to declare a pointer
* it is also used to derefence a pointer or retrieve the value
stored at address
*/

// proper syntax for funcs (look at braces)
// takes the left and right lists and the difference list
// differences between the two lists
func differences(left []int, right []int, newList *[]int) {
	for i := 0; i < len(left); i++ {

		/*
			no implicit conversions of types
			so ints do not convert to floats when they have to
			you have to explicitly cast
		*/

		var diff int = left[i] - right[i]

		/*
			used conditionals instead of importing Math
			bc Math takes and returns float64 for Abs func
		*/

		//proper syntax for if-else statements
		if diff < 0 {
			diff *= -1

		}
		*newList = append(*newList, diff)
	}
}

// takes the diff list and finds the total
func sum(finalList []int) int {
	sum := 0

	// _ when index is irrelevant
	for _, num := range finalList {
		sum += num
	}
	return sum
}

func recursion(num int, right []int) int{
	for true {
		
		var i int = length(right)/2;
		if num < right[i]{
			i = recursion(num, right[:i]);
		} else if num > right[i]{
			i = searching(num, right[i:])
		} else {
			return i
		}
		break;
}

func searching(num int, right []int){
	var i int = length(right)/2;
	
	}
}

/*
must include func
acts as entry point of the program
without these components go cannot make exec
*/

func main() {

	data, err := os.ReadFile("input.txt")
	if err != nil {

		fmt.Fprint(os.Stderr, "Error reading input.txt", err)
		os.Exit(1)
	}
	//initializing lists with given values
	//and a list that will hold differences
	var leftList []int
	var rightList []int
	diffList := []int{}

	fileInterp(data, &leftList, &rightList)

	/*
		lists or in go they call them slices
		have diff properties than the standard array
		they can change in length vs. arrays that have fixed length

		:= is for declaring new variable
		assigning new values use =
		you can use just = to declare but you will have to include
		things like var and type

	*/

	//sorting the lists
	insertionSort(leftList)
	insertionSort(rightList)

	/*using &
	slices are reference types, that means that they have
	a pointer to an array, length, and capacity
	you do not have to use & for existing elements
	bc both the original and copied slice header point to same
	underlying array
	if changing length, capacity, or re-slice (append)
	you must pass pointer to the slice
	& passes the pointer (memory address)
	*/

	//assigning diffList with differences
	differences(leftList, rightList, &diffList)

	//printing sum
	fmt.Println(sum(diffList))

}
