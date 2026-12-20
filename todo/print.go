package todo

import "fmt"

func (l *List) Print() {
	for _, t := range l.tasks {
		fmt.Println(t)
	}
}
