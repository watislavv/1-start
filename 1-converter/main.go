package main

import "fmt"

const (
	USDtoEUR float64 = 0.92
	USDtoRUB float64 = 83.04
	EURtoRUB float64 = USDtoRUB / USDtoEUR
)

func main() {
	fmt.Printf("Курс USD в EUR: %.2f\n", USDtoEUR)
	fmt.Printf("Курс USD в RUB: %.2f\n", USDtoRUB)
	fmt.Printf("Курс EUR в RUB: %.2f\n", EURtoRUB)

	OurWallet := getUserInput("Введите исходную валюту (USD, EUR, RUB): ")
	Cash := getCash()
	WantWallet := getUserInput("Введите валюту которую хотите получить: ")
	CalculateAndPrint(OurWallet, WantWallet, Cash)

}

func getUserInput(text string) string {
	var info string
	for {
		fmt.Print(text)
		fmt.Scan(&info)
		switch info {
		case "USD", "EUR", "RUB":
			return info
		default:
			fmt.Println("Ошибка! Введите USD, EUR или RUB.")
		}
	}
}

func getCash() float64 {
	var cash float64
	for {
		fmt.Print("Введите количество денег: ")
		_, err := fmt.Scan(&cash)
		if err != nil {
			fmt.Println("Ошибка! Введите количество денег числом.")
			var discard string
			fmt.Scanln(&discard)
		} else if cash <= 0 {
			fmt.Println("Ошибка! У вас должны быть деньги, проверьте знак.")
		} else {
			return cash
		}
	}
}

func CalculateAndPrint(OurWallet, WantWallet string, cash float64) {
	if OurWallet == WantWallet {
		fmt.Printf("Мы Вам ничего не поменяем : %.2f %s\n", cash, WantWallet)
		return
	}

	var result float64

	if OurWallet == "USD" && WantWallet == "EUR" {
		result = cash * USDtoEUR
	} else if OurWallet == "USD" && WantWallet == "RUB" {
		result = cash * USDtoRUB
	} else if OurWallet == "EUR" && WantWallet == "RUB" {
		result = cash * EURtoRUB
	} else if OurWallet == "EUR" && WantWallet == "USD" {
		result = cash / USDtoEUR
	} else if OurWallet == "RUB" && WantWallet == "USD" {
		result = cash / USDtoRUB
	} else if OurWallet == "RUB" && WantWallet == "EUR" {
		result = cash / EURtoRUB
	} else {
		fmt.Println("Вроде все перебрал.")
		return
	}
	fmt.Printf("Вы получите: %.2f %s в %.2f %s\n", cash, OurWallet, result, WantWallet)
}
