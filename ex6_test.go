package main

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

// 🧩 5. Простая файловая утилита (подсчёт строк)
// Описание:
// Напиши функцию:
// func CountLines(r io.Reader) int

func CountLines(r io.Reader) int {

	scanner := bufio.NewScanner(r)
	count := 0
	for scanner.Scan() {
		count++
	}

	return count
}
func TestCountLines(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"a\nb\nc\n", 3},
		{"one line", 1},
		{"", 0},
	}

	for _, tt := range tests {
		got := CountLines(strings.NewReader(tt.input))
		if got != tt.want {
			t.Errorf("CountLines(%q) = %v; want %v", tt.input, got, tt.want)
		}
	}
}
