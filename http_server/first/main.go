package main

import (
	"fmt"
	"net/http"
	"time"
)

func payHandler(w http.ResponseWriter, r *http.Request) {
	str := "Новый платеж обработан"
	b := []byte(str)
	_, err := w.Write(b)
	if err != nil {
		fmt.Println("Во время записи HTTP ответа произошла ошибка")
	} else {
		fmt.Println("Я корректно совершил оплату!")
	}

}
func cancelHandler(w http.ResponseWriter, r *http.Request) {
	str := "Оплата отменена!"
	b := []byte(str)
	_, err := w.Write(b)
	if err != nil {
		fmt.Println("Во время записи HTTP ответа произошла ошибка")
	} else {
		fmt.Println("Я корректно отменил оплату!")
	}

}
func handler(w http.ResponseWriter, r *http.Request) {
	str := "Hello, world!"
	b := []byte(str)
	_, err := w.Write(b)
	if err != nil {
		fmt.Println("Во время записи HTTP ответа произошла ошибка")
	} else {
		fmt.Println("Я корректно обработал HTTP запрос!")
	}

}
func rootHandler(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Hi!"))
	if err != nil {
		fmt.Println("err:", err.Error())
		return
	}
	fmt.Println("Handler отработал успешно")

}
func sleepHandler(w http.ResponseWriter, r *http.Request) {
	time.Sleep(5 * time.Second)
	_, err := w.Write([]byte("HTTP response!"))
	if err != nil {
		fmt.Println("err:", err.Error())
		return
	}
	fmt.Println("sleepHandler отработал успешно")

}
func main() { // задаем обработчики
	http.HandleFunc("/default", handler) // входящие соединения будут обрабатываться функцией handler
	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/cancel", cancelHandler)
	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/sleep", sleepHandler)
	// если придут с http запросом по паттерну ... тогда вызови этот хэндлер ... и обработай сетевой запрос следующим образом

	// запуск http сервера и блокирует выполнение программы на этой строчке
	fmt.Println("Запускаю HTTP сервер")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Произошла ошибка:", err.Error())
	}
	fmt.Println("Программа закончила свое выполнение")

}

// ввожу паттерн(эндпоинт) чтобы понять какой именно хэндлер вызвать
// localhost:9091/cancel

// Корневой паттерн "/"

// Под каждый хэндлер запускается отдельная горутина
