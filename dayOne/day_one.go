package main

/*
tells compiler that file is part of executable program
not a shared lib
*/

//for printing
import "fmt"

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

/*
must include func
acts as entry point of the program
without these components go cannot make exec
*/

func main() {

	/*
		lists or in go they call them slices
		have diff properties than the standard array
		they can change in length vs. arrays that have fixed length

		:= is for declaring new variable
		assigning new values use =
		you can use just = to declare but you will have to include
		things like var and type

	*/

	//initializing lists with given values
	//and a list that will hold differences
	leftList := []int{3, 4, 2, 1, 3, 3}
	rightList := []int{4, 3, 5, 3, 9, 3}
	diffList := []int{}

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
