package main

import (
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.URL.Path)
}
func main() {
	http.HandleFunc("/tasks/", handler) // чтобы обрабатывать сложные многосоставные паттерны - добавляем слэш (хочу обрабатывать не только запросы на /tasks но и если после /tasks что то есть )
	if err := http.ListenAndServe(":9091", nil); err != nil {
		fmt.Println("failed http server", err)
	}
}
