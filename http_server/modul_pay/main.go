package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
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

	Time time.Time
}
type HTTPResponse struct {
	Money          int       `json:"cash"`
	PaymentHistory []Payment `json:"phistory"`
}

func (p Payment) Println() {
	fmt.Println("Description:", p.Description)
	fmt.Println("USD:", p.USD)
	fmt.Println("FullName:", p.FullName)
	fmt.Println("Address:", p.Address)
}

/*
	func (p Payment) Validate() bool {
		if p.USD == 0 {
			return false
		}
		if p.Address == "" {
			return false
		}
	}
*/
var mtx = sync.Mutex{}
var money = 1000
var paymentHistory = make([]Payment, 0) // это создется слайд длинной и размерностью ноль?
func payHandler(w http.ResponseWriter, r *http.Request) { // если написать wr автоматически подставится
	var payment Payment
	if err := json.NewDecoder(r.Body).Decode(&payment); err != nil {
		fmt.Println("err:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	payment.Time = (time.Now())
	payment.Println()
	mtx.Lock()
	defer mtx.Unlock()
	if money-payment.USD >= 0 {
		money -= payment.USD
	}
	paymentHistory = append(paymentHistory, payment)
	httpResponse := HTTPResponse{
		Money:          money,
		PaymentHistory: paymentHistory,
	}
	b, err := json.Marshal(httpResponse)
	if err != nil {
		fmt.Println("err:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if _, err := w.Write(b); err != nil {
		fmt.Println("err:", err)
		return
	}
	fmt.Println("money:", money)
	fmt.Println("payment hystory:", paymentHistory)

}
func main() {
	http.HandleFunc("/pay", payHandler)

	if err := http.ListenAndServe(":9091", nil); err != nil {
		fmt.Println("Ошибка во время работы HTTP сервера:", err)
	}
}
