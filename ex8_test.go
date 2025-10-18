package main

import (
	"bytes"
	"io"
	"testing"
)

//🧩 2. Запись строк в файл (bufio.Writer)

// Описание:
// Реализуй функцию:
// func WriteLines(w io.Writer, lines []string)
// которая построчно записывает слайс строк в io.Writer, добавляя \n после каждой.

func WriteLines(w io.Writer, lines []string) {

	for _, v := range lines {
		w.Write([]byte(v + "\n"))
	}
}
func TestWriteLines(t *testing.T) {
	tests := []struct {
		lines []string
		want  string
	}{
		{[]string{"a", "b", "c"}, "a\nb\nc\n"},
		{[]string{"one"}, "one\n"},
		{[]string{}, ""},
	}

	for _, tt := range tests {
		var buf bytes.Buffer
		WriteLines(&buf, tt.lines)
		if buf.String() != tt.want {
			t.Errorf("WriteLines(%v) = %q; want %q", tt.lines, buf.String(), tt.want)
		}
	}
}
