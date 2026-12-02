package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

var money = 1000
var bank = 0
var mtx = sync.Mutex{}

func payHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("HTTP method: ", r.Method)
	if r.Method != http.MethodPatch {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	//у входящего http запроса берем поле Header типа map
	for key, value := range r.Header { // здесь зашита всякая служебная информация
		fmt.Println("k: ", key, "v: ", value)
	}
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		msg := "fail to read HTTP request body:" + err.Error()
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write http response", err)
		}
		return
	}
	httpRequestBodyString := string(httpRequestBody)          // зачем сначала в сторку преобразовывать а потом только в число
	paymentAmount, err := strconv.Atoi(httpRequestBodyString) // здесь используется одно из свойств := то что не все переменные должны быть новыми err мы просто перезаписываем? я где то читала что это не очень идиоматичнр
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		msg := "faild to convert HTTP body to integer:" + err.Error()
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write http response", err)
		}
		return
	}
	mtx.Lock()
	if money >= paymentAmount {
		money -= paymentAmount
		msg := "Оплата прошла успешно:" + strconv.Itoa(money)
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write http response", err)
		}
	}
	mtx.Unlock()

}
func saveHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		msg := "fail to read HTTP request body:" + err.Error()
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write http response", err)
		}
		return
	}
	httpRequestBodyString := string(httpRequestBody)
	saveAmount, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		msg := "faild to convert HTTP body to integer:" + err.Error()
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write http response", err)
		}
		return
	}
	mtx.Lock()
	if money >= saveAmount {
		money -= saveAmount
		bank += saveAmount
		fmt.Println("Новое значение money", money)
		fmt.Println("Новое значение bank", bank)
		msg := "Новое значение money " + strconv.Itoa(money) + "\nНовое значение bank " + strconv.Itoa(bank)
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write http response", err)
		}

	}
	mtx.Unlock()
}
func main() {
	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/save", saveHandler)
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error:", err.Error())
	}
}
