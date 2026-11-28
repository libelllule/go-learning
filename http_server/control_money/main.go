package main

import (
	"fmt"
	"net/http"
)

var money = 1000
var bank = 0

func payHandler(w http.ResponseWriter, r *http.Request) {

}
func saveHandler(w http.ResponseWriter, r *http.Request) {

}
func main() {
	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/save", saveHandler)
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error:", err.Error())
	}
}
