package main

import (
	"fmt"
	"strings"
)

func main() {
	currencyFrom, currencyCount, currencyTo := getUserInput()
	currencyCalculate(currencyCount, currencyFrom, currencyTo)
}

func inputCurrency(exclude string) string {
	for {
		var currency string
		fmt.Printf("Выберите валюту %s: ", currencyOptions(exclude))
		fmt.Scan(&currency)
		currency = strings.ToUpper(strings.TrimSpace(currency))
		if exclude != "" && currency == exclude {
			fmt.Println("Ошибка: исходная и целевая валюты должны отличаться.")
			continue
		}
		switch currency {
		case "USD", "EUR", "RUB":
			return currency
		default:
			fmt.Println("Ошибка ввода, повторите снова")
		}
	}
}

func inputAmount() float64 {
	for {
		var amount float64
		fmt.Print("Введите количество валюты для обмена: ")
		_, err := fmt.Scan(&amount)
		if err == nil && amount > 0 {
			return amount
		}
		fmt.Println("Ошибка ввода, попробуйте снова")
	}
}

func getUserInput() (string, float64, string) {
	currencyFrom := inputCurrency("")
	currencyAmount := inputAmount()
	currencyTo := inputCurrency(currencyFrom)
	return currencyFrom, currencyAmount, currencyTo
}

func currencyOptions(exclude string) string {
	options := []string{"USD", "EUR", "RUB"}
	var filtered []string
	for _, opt := range options {
		if opt == exclude {
			continue
		}
		filtered = append(filtered, opt)
	}
	return strings.Join(filtered, "/")
}

func currencyCalculate(currencyCount float64, currencyFrom string, currencyTo string) {
	const USDtoEUR = 0.86
	const USDtoRUB = 77.88
	EURtoUSD := 1 / USDtoEUR
	RUBtoUSD := 1 / USDtoRUB

	var result float64

	switch currencyFrom {
	case "USD":
		switch currencyTo {
		case "EUR":
			result = currencyCount * USDtoEUR
		case "RUB":
			result = currencyCount * USDtoRUB
		case "USD":
			result = currencyCount
		}
	case "EUR":
		switch currencyTo {
		case "USD":
			result = currencyCount * EURtoUSD
		case "RUB":
			result = currencyCount * EURtoUSD * USDtoRUB
		case "EUR":
			result = currencyCount
		}
	case "RUB":
		switch currencyTo {
		case "USD":
			result = currencyCount * RUBtoUSD
		case "EUR":
			result = currencyCount * RUBtoUSD * USDtoEUR
		case "RUB":
			result = currencyCount
		}
	}

	fmt.Printf("Итог: %.2f %s\n", result, currencyTo)
}
