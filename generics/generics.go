package generics

func First[T any](items []T) (T, bool) {
	var zero T
	if len(items) != 0 {
		return items[0], true
	}
	return zero, false
}

type Ordered interface {
	~int | ~float64 | ~string
}

func Sum[T Ordered](nums []T) T {
	var res T
	for _, num := range nums {
		res += num
	}
	return res
}

func Max[T Ordered](items []T) (T, bool) {
	var maxel T
	if len(items) != 0 {
		maxel = items[0]
		for _, item := range items {
			if item > maxel {
				maxel = item
			}
		}
		return maxel, true
	}
	return maxel, false
}

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := s.items[len(s.items)-1]
	s.items[len(s.items)-1] = zero
	s.items = s.items[:len(s.items)-1]
	return last, true
}

func (s *Stack[T]) Len() int {
	return len(s.items)
}

type Shape interface {
	Area() float64
}
type Rect struct {
	W, H float64
}

func (r Rect) Area() float64 {
	return r.H * r.W
}

func TotalArea[T Shape](shapes []T) float64 {
	var sum float64
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}
func TotalArea1(shapes []Shape) float64 {
	var res float64
	for _, shape := range shapes {
		res += shape.Area()
	}
	return res
}
