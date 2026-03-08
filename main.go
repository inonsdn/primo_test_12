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

	prevMinVal := 0

	// init value
	val1, val2, val3 := 0, 0, 0

	// flag to check each collection is processed done to last index yet?
	isDoneProcessedCol1 := idx1 < lastIdx1
	isDoneProcessedCol2 := idx2 > lastIdx2
	isDoneProcessedCol3 := idx3 > lastIdx3

	// loop until process all collection
	for !isDoneProcessedCol1 || !isDoneProcessedCol2 || !isDoneProcessedCol3 {

		// get value of each collection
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

		// get minimun value from the first idx of each
		if !isDoneProcessedCol1 && (isDoneProcessedCol2 || val1 <= val2) && (isDoneProcessedCol3 || val1 <= val3) {
			prevMinVal = val1
			idx1 -= 1
		} else if !isDoneProcessedCol2 && (isDoneProcessedCol3 || val2 <= val3) && (isDoneProcessedCol1 || val2 <= val1) {
			prevMinVal = val2
			idx2 += 1
		} else if !isDoneProcessedCol3 && (isDoneProcessedCol2 || val3 <= val2) && (isDoneProcessedCol1 || val3 <= val1) {
			prevMinVal = val3
			idx3 += 1
		}

		result = append(result, prevMinVal)
		fmt.Println(idx1, isDoneProcessedCol1, idx2, isDoneProcessedCol2, idx3, isDoneProcessedCol3, result)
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
