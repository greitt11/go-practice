package main

import "fmt"

type Product struct {
	Name  string
	Price float64
}

func applyDiscount(p *Product, percent float64) {
	p.Price *= 1 - percent/100
}

func rename(p *Product, newName string) {
	if p == nil {
		return // нечего менять, выходим
	}
	p.Name = newName
}

func printProduct(p Product) {
	fmt.Println(p)
}
func main() {
	p := Product{Name: "Книга", Price: 500}
	var point *Product
	applyDiscount(&p, 10)
	rename(&p, "Magazine")
	rename(point, "Журнал")
	printProduct(p)
	fmt.Println(point.Name)

}
