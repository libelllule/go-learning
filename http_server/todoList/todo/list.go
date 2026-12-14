package todo

type List struct {
	tasks map[string]Task
}

func NewList() *List { // почему не метод как для задачи например
	return &List{
		tasks: make(map[string]Task),
	}
}
func (l *List) AddTasks(task Task) {
	l.tasks[task.Title] = task // перезапись
}
func (l *List) ListTasks() map[string]Task {
	return l.tasks // почему так делать нельзя
}

func (l *List) DoneTask(title string) string {
	task, ok := l.tasks[title]
	if !ok {
		return taskNotFound
	}
	task.Done()
	l.tasks[title] = task
	return "" // зачем
}
func (l *List) DeleteTask(title string) string {
	_, ok := l.tasks[title]
	if !ok {
		return taskNotFound
	}
	delete(l.tasks, title) // что за функция она стандартная?
	return ""              // почему это возвращаем
}
