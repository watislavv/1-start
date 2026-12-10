package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {

	if len(os.Args) < 3 {
		fmt.Println("Ошибка! недостаточно аргументов.")
		fmt.Println("Введите <AVG,SUM или MED><1,2,3,4 etc.>")
		return
	}

	info := os.Args[1]
	numbersStr := strings.Join(os.Args[2:], ",")

	numbers, err := parseInfo(numbersStr)

	if err != nil {
		fmt.Printf("Ошибка ввода данных : %v\n", err)
		return
	}

	switch strings.ToUpper(info) {
	case "AVG":
		fmt.Printf("Среднее арифметическое: %.2f\n", calculateAVG(numbers))
	case "SUM":
		fmt.Printf("Сумма: %.2f\n", calculateSum(numbers))
	case "MED":
		fmt.Printf("Медиана: %.2f\n", calculateMed(numbers))
	default:
		fmt.Printf("Ошибка: Неизвестная операция `%s`. Доступны: AVG, SUM, MED\n", info)
	}
}

func parseInfo(input string) ([]float64, error) {
	delateProbel := strings.ReplaceAll(input, " ", "")
	stringParts := strings.Split(delateProbel, ",")
	numbers := make([]float64, 0, len(stringParts))

	for _, part := range stringParts {
		if part == "" {
			continue
		}
		num, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return nil, fmt.Errorf("`%s` не является числом", part)
		}
		numbers = append(numbers, num)
	}
	if len(numbers) == 0 {
		return nil, fmt.Errorf("Не передано ни одного числа")
	}

	return numbers, nil
}

func calculateSum(numbers []float64) float64 {
	var sum float64
	for _, num := range numbers {
		sum += num
	}
	return sum
}

func calculateAVG(numbers []float64) float64 {

	return calculateSum(numbers) / float64(len(numbers))

}

func calculateMed(numbers []float64) float64 {
	sortedNumbers := make([]float64, len(numbers))
	copy(sortedNumbers, numbers)
	sort.Float64s(sortedNumbers)

	count := len(sortedNumbers)
	med := count / 2

	if count%2 != 0 {
		return sortedNumbers[med]
	}
	return (sortedNumbers[med-1] + sortedNumbers[med]) / 2.0
}
