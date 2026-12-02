package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

// благодаря мьютексу выстроим горутины в очередь

var money = 1000
var bank = 0
var mtx = sync.Mutex{}

func payHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body) // передаем слайс байт (набор 0 и 1)
	if err != nil {
		fmt.Println("fail to read HTTP request body:", err) // можно не писать err.Error() т к Println автоматически выведет
		return
	}
	httpRequestBodyString := string(httpRequestBody)          // зачем сначала в сторку преобразовывать а потом только в число
	paymentAmount, err := strconv.Atoi(httpRequestBodyString) // здесь используется одно из свойств := то что не все переменные должны быть новыми err мы просто перезаписываем? я где то читала что это не очень идиоматичнр
	if err != nil {
		fmt.Println("faild to convert HTTP body to integer:", err)
		return
	}
	// взять блокировку на мьютекс
	mtx.Lock()
	if money >= paymentAmount {
		money -= paymentAmount
		fmt.Println("Оплата прошла успешно:", money)
	} else {
		fmt.Println("Не хватает денег для оплаты!")
	}
	// отпустить блокировку на мьютекс
	mtx.Unlock()

}
func saveHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("fail to read HTTP request body:", err)
		return
	}
	httpRequestBodyString := string(httpRequestBody)
	saveAmount, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		fmt.Println("faild to convert HTTP body to integer:", err)
		return
	}
	// взять блокировку на мьютекс
	mtx.Lock()
	if money >= saveAmount {
		money -= saveAmount
		bank += saveAmount
		fmt.Println("Новое значение money", money)
		fmt.Println("Новое значение bank", bank)
	} else {
		fmt.Println("Не хватает денег для того чтобы положить в копилку!")
	}
	// отпустить блокировку на мьютекс
	mtx.Unlock()
}
func main() {
	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/save", saveHandler)
	fmt.Println("Запускаю HTTP сервер")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error:", err.Error())
	}
}
