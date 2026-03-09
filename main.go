package main

import "fmt"

// given
// collection_1 already sorted from max to min
// collection_2, collection_3 already sorted from min(0) to max
// That returns sorted array by ascending.
func merge(collection_1 []int, collection_2 []int, collection_3 []int) []int {
	result := []int{}

	// set idx1 of collection 1 to be the last index of collection
	// because it's sorted by descending
	idx1 := len(collection_1) - 1
	lastIdx1 := 0

	// for other collection will set idx to be 0 which is the first index
	// because it's already sorted by ascending
	idx2, idx3 := 0, 0
	lastIdx2, lastIdx3 := len(collection_2)-1, len(collection_3)-1

	minVal := 0

	// init value
	val1, val2, val3 := 0, 0, 0

	// flag to check each collection is processed done to last index yet?
	isDoneProcessedCol1, isDoneProcessedCol2, isDoneProcessedCol3 := false, false, false

	// get min value of each collection
	// if cannot get the min value, will set that collection was done
	if idx1 >= lastIdx1 {
		val1 = collection_1[idx1]
	} else {
		isDoneProcessedCol1 = true
	}
	if idx2 <= lastIdx2 {
		val2 = collection_2[idx2]
	} else {
		isDoneProcessedCol2 = true
	}
	if idx3 <= lastIdx3 {
		val3 = collection_3[idx3]
	} else {
		isDoneProcessedCol3 = true
	}

	// loop until process all collection
	for !isDoneProcessedCol1 || !isDoneProcessedCol2 || !isDoneProcessedCol3 {

		// check in each condition to find the minimum value from 3 collections if collection is not done process
		// by checking with other currect value.
		// if found that is minimum value, will increase idx pointer to the next position
		if !isDoneProcessedCol1 && (isDoneProcessedCol2 || val1 <= val2) && (isDoneProcessedCol3 || val1 <= val3) {
			// collection 1 not done process and value 1 is minimum
			minVal = val1
			idx1 -= 1
		} else if !isDoneProcessedCol2 && (isDoneProcessedCol3 || val2 <= val3) && (isDoneProcessedCol1 || val2 <= val1) {
			// collection 2 not done process and value 2 is minimum
			minVal = val2
			idx2 += 1
		} else if !isDoneProcessedCol3 && (isDoneProcessedCol2 || val3 <= val2) && (isDoneProcessedCol1 || val3 <= val1) {
			// collection 3 not done process and value 3 is minimum
			minVal = val3
			idx3 += 1
		}

		// add value into result
		result = append(result, minVal)

		// re-calculate the min value for next index
		// if cannot get the min value, will set that collection was done
		if idx1 >= lastIdx1 {
			val1 = collection_1[idx1]
		} else {
			isDoneProcessedCol1 = true
		}
		if idx2 <= lastIdx2 {
			val2 = collection_2[idx2]
		} else {
			isDoneProcessedCol2 = true
		}
		if idx3 <= lastIdx3 {
			val3 = collection_3[idx3]
		} else {
			isDoneProcessedCol3 = true
		}
	}

	return result
}

func main() {
	c1 := []int{10, 5, 3, 1}
	c2 := []int{0, 1, 2, 10}
	c3 := []int{3, 5, 7}
	res := merge(c1, c2, c3)
	fmt.Println(res)

}
