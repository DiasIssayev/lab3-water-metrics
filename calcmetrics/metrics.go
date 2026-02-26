package calcmetrics

import "fmt"

// Package calcmetrics предоставляет функции
// для вычисления статистических показателей
// по фиксированному массиву чисел.
//
// Все функции работают только с count первыми
// элементами массива.

// Average вычисляет среднее значение по count элементам массива.
// Возвращает ошибку, если count <= 0.
func Average(a [31]float64, count int) (float64, error) {
	if count <= 0 {
		return 0, fmt.Errorf("невозможно вычислить среднее: count <= 0")
	}

	var sum float64
	for i := 0; i < count; i++ {
		sum += a[i]
	}

	return sum / float64(count), nil
}

// Max возвращает максимальное значение
// среди первых count элементов массива.
// Если count <= 0, возвращает 0.
func Max(a [31]float64, count int) float64 {
	if count <= 0 {
		return 0
	}

	max := a[0]
	for i := 1; i < count; i++ {
		if a[i] > max {
			max = a[i]
		}
	}

	return max
}

// CountAbove возвращает количество элементов,
// превышающих заданный порог threshold.
func CountAbove(a [31]float64, count int, threshold float64) int {
	counter := 0
	for i := 0; i < count; i++ {
		if a[i] > threshold {
			counter++
		}
	}
	return counter
}
