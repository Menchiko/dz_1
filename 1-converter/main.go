package main

import (
	"fmt"
	"strconv"
)

type mapConverter = map[string]float64

func main() {

	hello_convertor()
	result := currencyConverter()
	fmt.Println(result)
}
func mapConv() map[string]float64 {
	return mapConverter{
		// USD
		"USD_RUB": 83.01,
		"USD_GBP": 0.78,
		"USD_KZT": 447.14,
		"USD_TRY": 34.20,

		// EUR
		"EUR_RUB": 90.11,
		"EUR_GBP": 0.85,
		"EUR_KZT": 485.20,
		"EUR_TRY": 37.10,

		// CNY
		"CNY_RUB": 11.49,
		"CNY_GBP": 0.11,
		"CNY_KZT": 61.40,
		"CNY_TRY": 4.70,

		// JPY
		"JPY_RUB": 0.53,
		"JPY_GBP": 0.0051,
		"JPY_KZT": 2.85,
		"JPY_TRY": 0.22,
	}
}
func hello_convertor() {
	fmt.Println("Добро пожаловать в конвертор валют!")
}
func fromCurrency() string {

	for {
		curencyUser := " "
		fmt.Printf("Доступные исходные валюты:\n1)USD\n2)EUR\n3)CNY\n4)JPY\n")
		fmt.Printf("Ввод исходной валюты: ")
		fmt.Scan(&curencyUser)
		//

		switch curencyUser {
		case "USD", "1":
			fmt.Println("Вы выбрали: USD")
			return "USD"
		case "EUR", "2":
			fmt.Println("Вы выбрали: EUR")
			return "EUR"
		case "CNY", "3":
			fmt.Println("Вы выбрали: CNY")
			return "CNY"
		case "JPY", "4":
			fmt.Println("Вы выбрали: JPY")
			return "JPY"
		default:
			fmt.Println("Такой валюты нет!")
			continue
		}

	}
}
func selectedCurrency() string {
	for {
		fmt.Println("Выберите вылюту в которую хотите перевести")
		fmt.Printf("Доступные выходные валюты:\n1)RUB\n2)GBP\n3)KZT\n4)TRY\n")
		outCurrency := ""
		fmt.Scan(&outCurrency)
		//
		switch outCurrency {
		case "RUB", "1":
			fmt.Println("Вы выбрали: RUB")
			return "RUB"
		case "GBP", "2":
			fmt.Println("Вы выбрали: GBP")
			return "GBP"
		case "KZT", "3":
			fmt.Println("Вы выбрали: KZT")
			return "KZT"
		case "TRY", "4":
			fmt.Println("Вы выбрали: TRY")
			return "TRY"
		default:
			fmt.Println("Такой валюты нет!")
			continue
		}
	}

}
func sumCurrency() float64 {
	input := ""
	sum := 0.0
	for {
		fmt.Println("Введите сумму для обмена:")
		fmt.Scan(&input)
		val, err := strconv.ParseFloat(input, 64)
		if err != nil {
			fmt.Println("Введите числовое значение!")
			continue
		} else {
			sum = val
			break
		}

	}
	return sum
}
func currencyConverter() string {
	result := 0.0
	inputUserCurrency := fromCurrency()
	outoutUserCurrency := selectedCurrency()
	mp := mapConv()
	sum := sumCurrency()
	for key, val := range mp {
		if (inputUserCurrency + "_" + outoutUserCurrency) == key {
			result = sum * val
		}
	}

	resultF := fmt.Sprintf("Вы выбрали обменять: %s на %s\nИтоговая сумма которую вы получаете: %.2f", inputUserCurrency, outoutUserCurrency, result)
	return resultF
}
