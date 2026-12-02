package main

import "fmt"

func main() {
	pages := 320
	weight := 0.45
	title := "Мастер и Маргарита"
	var available bool = true

	fmt.Println("Страниц:", pages)
	fmt.Println("Вес:", weight)
	fmt.Println("Название:", title)
	fmt.Println("В наличии:", available)
}
