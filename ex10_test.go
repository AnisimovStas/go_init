package main

import (
	"bufio"
	"io"
	"strconv"
	"strings"
	"testing"
)

// 🧩 4. Сумма чисел из файла (bufio.Scanner + strconv.Atoi)
// Описание:
// Файл содержит числа, каждое на новой строке.
// Реализуй:
// func SumFromReader(r io.Reader) int
// которая читает файл, преобразует строки в числа и возвращает сумму.

func SumFromReader(r io.Reader) int {
	scanner := bufio.NewScanner(r)
	var sum int

	for scanner.Scan() {
		line := scanner.Text()
		number, err := strconv.Atoi(line)
		if err != nil {
			return 0
		}
		sum += number
	}
	return sum
}
func TestSumFromReader(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"1\n2\n3\n", 6},
		{"10\n-5\n2\n", 7},
		{"", 0},
	}

	for _, tt := range tests {
		got := SumFromReader(strings.NewReader(tt.input))
		if got != tt.want {
			t.Errorf("SumFromReader(%q) = %v; want %v", tt.input, got, tt.want)
		}
	}
}
