package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Incrementer interface {
	Increment()
}
type Rect struct{ W, H float64 }
type Circle struct{ R float64 }
type Counter struct{ value int }

func (c *Counter) Increment() { c.value++ }

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

func Run(i Incrementer) {
	for j := 0; j < 3; j++ {
		i.Increment()
	}
}

func TotalArea(shapes []Shape) float64 {
	var c float64
	for _, s := range shapes {
		c += s.Area()
	}
	return c
}

func main() {
	s := []Shape{Rect{2, 5}, Circle{3}}
	for _, shape := range s {
		fmt.Println(shape.Area())
	}
	fmt.Println(TotalArea(s))
	var a Counter
	Run(&a)
	fmt.Println(a)
}
