package main

import "fmt"

func lastTwo(nums []int) []int {
	if len(nums) < 2 {
		res := make([]int, len(nums))
		copy(res, nums)
		return res
	}
	res := make([]int, 2, 2)
	copy(res, nums[len(nums)-2:])
	return res
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	res := lastTwo(nums)
	res[0] = 100

	fmt.Println(nums)              // [1 2 3 4 5]
	fmt.Println(res)               // [100 5]
	fmt.Println(lastTwo([]int{7})) // [7]
	fmt.Println(lastTwo([]int{}))  // []
}
