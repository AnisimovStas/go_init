package main

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

// Напиши свой аналог io.LimitReader, который читает не больше N байт из источника.
type LimitedReader struct {
	R io.Reader
	N int64
}

func (l *LimitedReader) Read(p []byte) (int, error) {

	if int64(len(p)) > l.N {
		p = p[:l.N]
	}

	n, err := l.R.Read(p)
	if err != nil {
		return 0, nil
	}
	return n, err
}

// Реализуй метод:
// func (l *LimitedReader) Read(p []byte) (int, error)
// который останавливает чтение, когда N <= 0.

func TestLimitedReader(t *testing.T) {
	tests := []struct {
		input string
		n     int64
		want  string
	}{
		{"abcdef", 3, "abc"},
		{"hello", 10, "hello"},
		{"world", 0, ""},
	}

	for _, tt := range tests {
		r := &LimitedReader{R: strings.NewReader(tt.input), N: tt.n}
		buf := make([]byte, 64)
		n, _ := r.Read(buf)
		got := string(buf[:n])
		if got != tt.want {
			t.Errorf("LimitedReader(%q, %d) = %q; want %q", tt.input, tt.n, got, tt.want)
		} else {
			fmt.Printf("LimitedReader(%q, %d) = %q; want %q \n", tt.input, tt.n, got, tt.want)
		}
	}
}
