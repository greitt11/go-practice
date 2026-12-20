package main

import (
	"errors"
	"fmt"
	"strings"
)

func sumEven(nums []int) int {
	total := 0
	for _, num := range nums {
		if num%2 == 0 {
			total += num
		}
	}
	return total
}

func countWords(text string) map[string]int {
	m := make(map[string]int)
	words := strings.Fields(text)
	for _, word := range words {
		m[word]++
	}
	return m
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

func average(nums []int) (float64, error) {
	total := 0
	if len(nums) == 0 {
		return 0.0, errors.New("слайс пустой")
	}
	for _, num := range nums {
		total += num
	}
	return float64(total) / float64(len(nums)), nil
}
func minMax(nums []int) (int, int, error) {
	if len(nums) == 0 {
		return 0, 0, errors.New("пустой слайс")
	}
	minn, maxx := nums[0], nums[0]
	for _, num := range nums {
		if num > maxx {
			maxx = num
		}
		if num < minn {
			minn = num
		}
	}
	return minn, maxx, nil
}

type Student struct {
	Name   string
	Grades []int
}

func averageGrade(s Student) (float64, error) {
	if len(s.Grades) == 0 {
		return 0, errors.New("оценок нет")
	}
	total := 0
	for _, grade := range s.Grades {
		total += grade
	}
	return float64(total) / float64(len(s.Grades)), nil
}

func bestStudent(students []Student) (Student, error) {
	if len(students) == 0 {
		return Student{}, errors.New("список студентов пуст")
	}
	maxAverage, _ := averageGrade(students[0])
	bestIdx := 0
	for i, nowStudent := range students {
		nowAverage, _ := averageGrade(nowStudent)
		if maxAverage < nowAverage {
			maxAverage = nowAverage
			bestIdx = i
		}
	}
	return students[bestIdx], nil
}

type Product struct {
	Name     string
	Category string
	Price    int
	Quantity int
}

func totalValue(products []Product) int {
	total := 0
	for _, product := range products {
		total += product.Price * product.Quantity
	}
	return total
}

func groupByCategory(products []Product) map[string][]Product {
	m := make(map[string][]Product)
	for _, product := range products {
		m[product.Category] = append(m[product.Category], product)
	}
	return m
}

func makeOlder(age *int) {
	*age++
}

func main() {
	age := 26
	makeOlder(&age)
	fmt.Println(age) // 27
}
