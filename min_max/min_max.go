package minmax

func MinMaxInSlice(numbers []int) (min, max int) {
	min = numbers[0]
	max = numbers[0]

	for _, v := range numbers {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return
}
