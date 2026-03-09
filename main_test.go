package main

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	// collection_1 already sorted from max to min
	// collection_2, collection_3 already sorted from min(0) to max
	// That returns sorted array by ascending.
	testCases := []struct {
		name           string
		collection1    []int
		collection2    []int
		collection3    []int
		expectedResult []int
	}{
		{
			name:           "all empty",
			collection1:    []int{},
			collection2:    []int{},
			collection3:    []int{},
			expectedResult: []int{},
		},
		{
			name:           "all same",
			collection1:    []int{0, 0},
			collection2:    []int{0, 0},
			collection3:    []int{0, 0},
			expectedResult: []int{0, 0, 0, 0, 0, 0},
		},
		{
			name:           "normal",
			collection1:    []int{10, 6, 2, 1},
			collection2:    []int{-5, 0, 2, 7},
			collection3:    []int{-10, -1, 0, 4},
			expectedResult: []int{-10, -5, -1, 0, 0, 1, 2, 2, 4, 6, 7, 10},
		},
		{
			name:           "one empty",
			collection1:    []int{},
			collection2:    []int{-5, 0, 2, 7},
			collection3:    []int{-10, -1, 0, 4},
			expectedResult: []int{-10, -5, -1, 0, 0, 2, 4, 7},
		},
		{
			name:           "second empty",
			collection1:    []int{10, 6, 2, 1},
			collection2:    []int{},
			collection3:    []int{-10, -1, 0, 4},
			expectedResult: []int{-10, -1, 0, 1, 2, 4, 6, 10},
		},
		{
			name:           "third empty",
			collection1:    []int{10, 6, 2, 1},
			collection2:    []int{-5, 0, 2, 7},
			collection3:    []int{},
			expectedResult: []int{-5, 0, 1, 2, 2, 6, 7, 10},
		},
		{
			name:           "len not equal",
			collection1:    []int{10, 1},
			collection2:    []int{1, 4, 7},
			collection3:    []int{-10, -1, 0, 4},
			expectedResult: []int{-10, -1, 0, 1, 1, 4, 4, 7, 10},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			results := merge(testCase.collection1, testCase.collection2, testCase.collection3)
			if !reflect.DeepEqual(results, testCase.expectedResult) {
				t.Fatalf("merge failed with case '%s' result is %v expected %v", testCase.name, results, testCase.expectedResult)
			} else {
				t.Logf("merge success with case '%s", testCase.name)
			}
		})
	}
}
