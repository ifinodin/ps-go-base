package main

import "fmt"

func main() {
	const USDtoEUR = 0.86
	const USDtoRUB = 77.88
	EURtoRUB := USDtoRUB / USDtoEUR
	fmt.Println(EURtoRUB)
	currencyCount, currencyFrom, currencyTo := getUserInput()
	currencyCalculate(currencyCount, currencyFrom, currencyTo)
}

func getUserInput() (float64, string, string){
	var currencyCount float64
	var currencyFrom string
	var currencyTo string
	fmt.Println("Введите количество валюты:")
	fmt.Scan(&currencyCount)
	fmt.Println("Введите исходную валюту:")
	fmt.Scan(&currencyFrom)
	fmt.Println("Введите целевую валюту:")
	fmt.Scan(&currencyTo)
	return currencyCount, currencyFrom, currencyTo
}

func currencyCalculate(currencyCount float64, currencyFrom string, currencyTo string){
}

