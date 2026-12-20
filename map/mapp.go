package main

import (
	"fmt"
	"slices"
)

type User struct{ Score int }

func AddScore(users map[string]User, name string, n int) bool {
	v, ok := users[name]
	if ok {
		v.Score += n
		users[name] = v
		return true
	}
	return false
}

func SortedNames(users map[string]User) []string {
	var s []string
	for name := range users {
		s = append(s, name)
	}
	slices.Sort(s)
	return s
}

func change(m map[string]int) {
	m["a"] = 100
	m = map[string]int{"b": 2}
	m["c"] = 3
}
func countWords(words []string) map[string]int {
	result := make(map[string]int)
	for _, word := range words {
		result[word]++
	}
	return result
}

func twoSum(nums []int, target int) []int {
	m := make(map[int]int)
	for i, num := range nums {
		nowtarget := target - num
		v, ok := m[nowtarget]
		if ok {
			return []int{v, i}
		}
		m[num] = i

	}
	return nil
}
func main() {
	m := map[string]int{"a": 1}
	change(m)
	fmt.Println(m)

	users := map[string]User{"alex": {Score: 10}}

	fmt.Println(AddScore(users, "alex", 5)) // true
	fmt.Println(AddScore(users, "bob", 5))  // false
	fmt.Println(users)                      // map[alex:{15}]
}
