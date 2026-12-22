package todo

type List struct {
	tasks map[string]Task
}

func NewList() *List { // функция конструктор с префиксом New
	return &List{
		tasks: make(map[string]Task),
	}
}
func (l *List) AddTasks(task Task) error {
	if _, ok := l.tasks[task.Title]; ok {
		return ErrTaskAlreadyExists
	}
	l.tasks[task.Title] = task
	return nil
}

func (l *List) GetTask(title string) (Task, error) {
	task, ok := l.tasks[title]
	if !ok {
		return Task{}, ErrTaskNotFound
	}
	return task, nil
}
func (l *List) ListTasks() map[string]Task { // мы сздем поле tasks приватным, но через метод разрешила дюбому его изменять (так ка возвращаю указатель на одну и ту же область памяти)
	tmp := make(map[string]Task, len(l.tasks))
	for k, v := range l.tasks {
		tmp[k] = v
	}
	return tmp
}
func (l *List) ListUnCompletedTasks() map[string]Task {
	uncompletedTasks := make(map[string]Task)
	for title, task := range l.tasks {
		if !task.IsCompleted {
			uncompletedTasks[title] = task
		}
	}
	return uncompletedTasks
}
func (l *List) CompleteTask(title string) error {
	task, ok := l.tasks[title]
	if !ok {
		return ErrTaskNotFound
	}
	task.Complete()
	l.tasks[title] = task
	return nil
}
func (l *List) UnCompleteTask(title string) error {
	task, ok := l.tasks[title]
	if !ok {
		return ErrTaskNotFound
	}
	task.UnComplete()
	l.tasks[title] = task
	return nil
}
func (l *List) DeleteTask(title string) error {
	_, ok := l.tasks[title]
	if !ok {
		return ErrTaskNotFound
	}
	delete(l.tasks, title)
	return nil
}
