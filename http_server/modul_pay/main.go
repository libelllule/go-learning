package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

func (p Payment) Println() {
	fmt.Println("Description:", p.Description)
	fmt.Println("USD:", p.USD)
	fmt.Println("FullName:", p.FullName)
	fmt.Println("Address:", p.Address)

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
	var payment Payment
	if err := json.Unmarshal(httpRequestBody, &payment); err != nil {
		fmt.Println("err:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	payment.Println()

	mtx.Lock()
	defer mtx.Unlock()
	if money-payment.USD >= 0 {
		money -= payment.USD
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
