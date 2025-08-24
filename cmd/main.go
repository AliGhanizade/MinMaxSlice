package main

import (
	minmax "MinMaxSlice/min_max"
	"fmt"
)

func main() {
	slice1 := []int{1, 5, 2, 3, 4, 5, 6, 9, 8, 7, 10}
	min, max := minmax.MinMaxInSlice(slice1)
	fmt.Printf("in slice : %v\nmax : %d\nmin : %d\n", slice1, max, min)
	slice2 := []int{156, 5254, 25445, 354345, 435435, 535435, 63543, 23429, 354348, 35547, 13544530}
	min, max = minmax.MinMaxInSlice(slice2)
	fmt.Printf("in slice : %v\nmax : %d\nmin : %d\n", slice2, max, min)
}
