package generics

func SumInts(nums []int) int {
	var res int
	for _, num := range nums {
		res += num
	}
	return res
}

func SumFloats(nums []float64) float64 {
	var res float64
	for _, num := range nums {
		res += num
	}
	return res
}
