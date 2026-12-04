package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Payment struct { // клиент должен передавать сразу два сообщения в одном запросе в одном теле
	// Описание покупки
	Description string `json:"description"`
	// Сумма покупки
	USD int `json:"usd"`
	// ФИО
	FullName string `json:"fullName"`
	// Место прописки человека, совершившего покупку
	Address string `json:"address"`
}

var mtx = sync.Mutex{}
var money = 1000
var paymentHistory = make([]Payment, 0) // это создется слайд длинной и размерностью ноль?
func payHandler(w http.ResponseWriter, r *http.Request) { // если написать wr автоматически подставится
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	httpRequestBodyString := string(httpRequestBody)       // зачем в строку переводить было в прошлых серверах
	parts := strings.SplitN(httpRequestBodyString, ",", 2) // слайс строк
	if len(parts) != 2 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	usd, err := strconv.Atoi(parts[0])
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	payment := Payment{
		Description: parts[1],
		USD:         usd,
	}
	mtx.Lock()
	defer mtx.Unlock()
	if money-usd >= 0 {
		money -= usd
	}
	paymentHistory = append(paymentHistory, payment)
	fmt.Println("money:", money)
	fmt.Println("payment hystory:", paymentHistory)

}
func main() {
	http.HandleFunc("/pay", payHandler)

	if err := http.ListenAndServe(":9091", nil); err != nil {
		fmt.Println("Ошибка во время работы HTTP сервера:", err)
	}
}
