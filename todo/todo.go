package todo

import "awesomeProject/task"

type List struct {
	tasks  []task.Task
	nextID int
}

func NewList() *List {
	return &List{nextID: 1}
}

func (l *List) Add(title string) task.Task {
	t := task.New(l.nextID, title)
	l.tasks = append(l.tasks, t)
	l.nextID++
	return t

}

func (l *List) Complete(id int) bool {
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			l.tasks[i].Complete()
			return true
		}
	}
	return false
}
