package task

import "strings"

type Task struct {
	ID    int
	Title string
	Done  bool
}

func New(id int, title string) Task {
	title = normalizeTitle(title)
	return Task{id, title, false}
}

func normalizeTitle(s string) string {
	title := strings.TrimSpace(s)
	return title

}

func (t *Task) Complete() {
	t.Done = true
}
