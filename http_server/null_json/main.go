package main

import (
	"encoding/json"
	"net/http"
)

type MyInterface interface {
	Get() int
	Set(int) int
}

type MyStruct struct {
	Integer1  int
	Intege2   *int
	Interface MyInterface
}

func main() {
	http.HandleFunc("/default", func(w http.ResponseWriter, r *http.Request) {
		a := 10
		myStruct := MyStruct{
			Intege2: &a,
		} // кажде поле принимает значение по умолчанию
		b, _ := json.MarshalIndent(myStruct, "", "    ")
		w.Write(b)
	})
	http.ListenAndServe(":9090", nil)
}

// null в JSON — специальное значение, обозначающее явное отсутствие значения.
// json.MarshalIndent() автоматически  разыменовывает и сериализует значение, на которое указывает указатель.
