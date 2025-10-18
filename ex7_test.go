package main

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

// 🧩 1. Чтение файла построчно (bufio.Scanner)
// Описание:
// Реализуй функцию
// func ReadLines(r io.Reader) []string
//которая построчно читает данные из io.Reader и возвращает слайс строк (без \n).

func ReadLines(r io.Reader) []string {
	scanner := bufio.NewScanner(r)
	var lines []string

	for scanner.Scan() {
		line := scanner.Bytes()
		lines = append(lines, string(line))
	}
	return lines
}

func TestReadLines(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{"one\ntwo\nthree\n", []string{"one", "two", "three"}},
		{"hello\n", []string{"hello"}},
		{"", []string{}},
	}

	for _, tt := range tests {
		got := ReadLines(strings.NewReader(tt.input))
		if len(got) != len(tt.want) {
			t.Errorf("expected %d lines, got %d", len(tt.want), len(got))
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("line %d: got %q, want %q", i, got[i], tt.want[i])
			}
		}
	}
}
