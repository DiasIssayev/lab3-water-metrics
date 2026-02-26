package datafile

import (
	"bufio"
	"errors"
	"os"
	"strconv"
)

const MAX = 31

// GetFloats читает числа из файла.
// Возвращает массив фиксированного размера,
// фактическое количество считанных элементов
// и возможную ошибку.
//
// Если строк больше MAX, возвращается ошибка.
func GetFloats(fileName string) ([MAX]float64, int, error) {
	var values [MAX]float64

	file, err := os.Open(fileName)
	if err != nil {
		return values, 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0

	for scanner.Scan() {
		if count >= MAX {
			return values, count, errors.New("файл содержит больше MAX строк")
		}

		num, err := strconv.ParseFloat(scanner.Text(), 64)
		if err != nil {
			return values, count, err
		}

		values[count] = num
		count++
	}

	if err := scanner.Err(); err != nil {
		return values, count, err
	}

	return values, count, nil
}
