package todo

import "time"

type Task struct {
	Title       string
	Description string
	IsDone      bool

	CreatedAt time.Time
	DoneAt    *time.Time // почему где то указатель а где то сама структура Time
}

func NewTask(title string, description string) Task {
	return Task{
		Title:       title,
		Description: description,
		IsDone:      false,

		CreatedAt: time.Now(),
		DoneAt:    nil,
	}
}

func (t *Task) Done() {
	doneTime := time.Now()
	t.IsDone = true      // могу ли я сразу в DoneTime положить или нет и почему
	t.DoneAt = &doneTime // зачем мы все таки работем с адресом
}
