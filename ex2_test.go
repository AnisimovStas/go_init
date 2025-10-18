package main

import (
	"io"
	"strings"
	"testing"
)

// 🧩 1. TrimReader (обёртка над io.Reader)

// Описание:
// Реализуй тип:
type TrimReader struct {
	r io.Reader
}

// Он должен читать данные из r, но обрезать пробелы и переводы строк в начале и конце потока.
// Используй strings.TrimSpace(string(buf[:n])).
func (tr TrimReader) Read(b []byte) (int, error) {
	buff, err := io.ReadAll(tr.r)
	if err != nil {
		return 0, nil
	}
	trimmed := strings.TrimSpace(string(buff))

	n := copy(b, []byte(trimmed))

	return n, nil
}

func TestTrimReader(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"   hello   ", "hello"},
		{"\n\nworld\n", "world"},
		{"nochange", "nochange"},
	}

	for _, tt := range tests {
		r := TrimReader{r: strings.NewReader(tt.input)}
		buf := make([]byte, 64)
		n, _ := r.Read(buf)
		got := string(buf[:n])
		if got != tt.want {
			t.Errorf("TrimReader(%q) = get: %q; want %q", tt.input, got, tt.want)
		}
	}
}
