package main

import "fmt"

func main() {
	const USDtoEUR float64 = 0.92
	const USDtoRUB float64 = 83.04

	const EURtoRUB float64 = USDtoRUB / USDtoEUR

	fmt.Printf("Курс USD в EUR: %.2f\n", USDtoEUR)
	fmt.Printf("Курс USD в RUB: %.2f\n", USDtoRUB)
	fmt.Printf("Курс EUR в RUB: %.2f\n", EURtoRUB)

}
