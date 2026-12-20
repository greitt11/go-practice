package main

import (
	"errors"
	"fmt"
)

type Student struct {
	Name   string
	Grades []int
}

func (s Student) AverageGrade() (float64, error) {
	if len(s.Grades) == 0 {
		return 0, errors.New("нет оценок")
	}
	count := 0
	for _, grade := range s.Grades {
		count += grade
	}
	return float64(count) / float64(len(s.Grades)), nil
}

func (s *Student) AddGrade(g int) {
	s.Grades = append(s.Grades, g)
}

type Celsius float64

func (c Celsius) ToF() float64 {
	return float64(c)*9/5 + 32
}

func (c Celsius) IsFreezing() bool {
	return c <= 0
}

type Counter struct {
	value int
}

func (c *Counter) Increment() {
	c.value++
}
func (c *Counter) Reset() {
	c.value = 0
}
func (c Counter) Value() int {
	return c.value
}
func main() {
	var val Counter
	val.Increment()
	val.Increment()
	val.Increment()
	fmt.Println(val.Value())
	val.Reset()
	fmt.Println(val.Value())
}
