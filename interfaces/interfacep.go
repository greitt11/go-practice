package main

/*import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
	String() string
}

type Rect struct{ W, H float64 }

type Circle struct{ R float64 }

type Triangle struct{ A, B, C float64 }

func (r Rect) Area() float64        { return r.H * r.W }
func (r Rect) Perimeter() float64   { return 2 * (r.H + r.W) }
func (r Rect) String() string       { return fmt.Sprintf("Rect %vx%v", r.W, r.H) }
func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }
func (c Circle) String() string     { return fmt.Sprintf("Circle r = %v", c.R) }
func (t Triangle) Area() float64 {
	p := (t.A + t.B + t.C) / 2
	return math.Sqrt(p * (p - t.A) * (p - t.B) * (p - t.C))
}
func (t Triangle) Perimeter() float64 { return t.A + t.B + t.C }
func (t Triangle) String() string     { return fmt.Sprintf("Triangle %v/%v/%v", t.A, t.B, t.C) }
func TotalArea(shapes []Shape) float64 {
	var c float64
	for _, s := range shapes {
		c += s.Area()
	}
	return c
}

func Describe(s Shape) {
	switch v := s.(type) {
	case Rect:
		fmt.Printf("прямоугольник, ширина %v\n", v.W)
	case Circle:
		fmt.Printf("круг, радиус %v\n", v.R)
	case Triangle:
		fmt.Printf("треугольник, периметр %v\n", v.Perimeter())
	default:
		fmt.Println("неизвестная фигура")
	}
}

func main() {
	shapes := []Shape{Rect{2, 5}, Circle{1}, Triangle{3, 4, 5}}
	for _, s := range shapes {
		fmt.Println(s.String(), s.Area(), s.Perimeter())
	}
	fmt.Println(TotalArea(shapes))
	for _, s := range shapes {
		Describe(s)
	}
}
