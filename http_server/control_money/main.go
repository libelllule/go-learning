package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// благодаря мьютексу выстроим горутины в очередь

var money = atomic.Int64{} // изначально в атомик нельзя положить никакое значение
var bank = atomic.Int64{}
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
	if money.Load() >= int64(paymentAmount) {
		time.Sleep(3 * time.Second)
		money.Add(int64(-paymentAmount))
		fmt.Println("Оплата прошла успешно:", money.Load())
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
	if money.Load() >= int64(saveAmount) {
		money.Add(-int64(saveAmount))
		bank.Add(int64(saveAmount))
		fmt.Println("Новое значение money", money.Load())
		fmt.Println("Новое значение bank", bank.Load())
	} else {
		fmt.Println("Не хватает денег для того чтобы положить в копилку!")
	}
	// отпустить блокировку на мьютекс
	mtx.Unlock()
}
func main() {
	money.Add(50) // почему мы можем так писать то есть прибавлять если у нас нет никакого начального значения
	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/save", saveHandler)
	fmt.Println("Запускаю HTTP сервер")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error:", err.Error())
	}
}

// изучит atomic
/*
Поскольку оператор : = позволяет присваивать значения одновременно и но. вым, и существующим переменным, иногда он создает новые переменные вместо использования уже существующих так, как вы задумывали (подробне об этом будет рассказано в подразделе «Затенение переменных» на с. 89).
В таком случае лучше явно объявить все новые переменные с помощью ключевого слова var, чтобы однозначно указать, какие переменные являются новыми, а затем присвоить значения одновременно и новым, и старым пере-менным, используя оператор присваивания (=).
*/

// гонка данных на уровне одной переменной или на уровне целой операции ( у нас случай с операцией а как будет выглядеть для одной переменной)
