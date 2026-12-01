package main

import (
	"fmt"
	"sync"
	"time"
)

type SafeCounter struct {
	mu sync.Mutex
	v  map[string]int
}

func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	c.v[key]++
	c.mu.Unlock()
}
func (c *SafeCounter) Value(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.v[key]
}
func main() {
	c := SafeCounter{v: make(map[string]int)}
	for i := 0; i < 1000; i++ {
		go c.Inc("somekey")
	}
	time.Sleep(time.Second)
	fmt.Println(c.Value("somekey"))
}

/*
Мьютекс — это структура с внутренним состоянием.
Горутины обращаются к одному экземпляру этой структуры в памяти.
Lock() проверяет и атомарно изменяет её состояние.
Если мьютекс уже занят, повторный Lock() будет ждать.
Unlock() освобождает мьютекс, позволяя другой горутине его захватить.

CAS (Compare-And-Swap) — это атомарная операция «сравнить и заменить».(для избежания гонки данных)


ПОСМОТРИ ПОТОМ ЧТО ТАКОЕ WAIT GROUP
Пока выполняется main, остальные горутины могут работать независимо друг от друга. Но как только main завершится, завершится вся программа.
*/
