package main

import "fmt"

func main() {
	const USDtoEUR float64 = 0.92
	const USDtoRUB float64 = 83.04
	const EURtoRUB float64 = USDtoRUB / USDtoEUR

	Info := GetUserInput()
	Calculate("USD", "EUR", Info)

	fmt.Printf("Курс USD в EUR: %.2f\n", USDtoEUR)
	fmt.Printf("Курс USD в RUB: %.2f\n", USDtoRUB)
	fmt.Printf("Курс EUR в RUB: %.2f\n", EURtoRUB)

}

func GetUserInput() int {
	var money int
	fmt.Println("Введите кол-во денег: ")
	fmt.Scan(&money)
	return money

}

func Calculate(from, to string, Info int) {

	fmt.Printf("Конвертируем %d из %s в %s\n", Info, from, to)
}
