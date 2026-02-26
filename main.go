package main

import (
	"fmt"

	"github.com/DiasIssayev/lab3-water-metrics/calcmetrics"
	"github.com/DiasIssayev/lab3-water-metrics/datafile"
)

const NORMAL = 250.0

func main() {
	values, count, err := datafile.GetFloats("data.txt")
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}

	if count == 0 {
		fmt.Printf("Файл пуст.\n")
		return
	}

	total := 0.0
	for i := 0; i < count; i++ {
		total += values[i]
	}

	avg, err := calcmetrics.Average(values, count)
	if err != nil {
		fmt.Printf("Ошибка среднего: %v\n", err)
		return
	}

	max := calcmetrics.Max(values, count)
	daysAbove := calcmetrics.CountAbove(values, count, NORMAL)

	fmt.Printf("Отчёт по расходу воды\n")
	fmt.Printf("Количество дней: %d\n", count)
	fmt.Printf("Суммарный расход: %.2f\n", total)
	fmt.Printf("Средний расход: %.2f\n", avg)
	fmt.Printf("Максимальный расход: %.2f\n", max)
	fmt.Printf("Дней выше нормы (%.2f): %d\n", NORMAL, daysAbove)
}
