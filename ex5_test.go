package main

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

// 🧩 4. Кастомная ошибка
// Описание:
// Создай тип ошибки:
type NegativeError struct {
	Value int
}

func (e NegativeError) Error() string {
	return fmt.Sprintf("Error for value: %d", e.Value)
}

func SqrtInt(n int) (float64, error) {
	if n < 0 {
		return 0, NegativeError{n}
	}

	return math.Sqrt(float64(n)), nil
}

//и реализуй:
// func (e NegativeError) Error() string
//Создай функцию:
// func SqrtInt(n int) (float64, error)
//которая возвращает ошибку NegativeError, если n < 0,
// иначе возвращает квадратный корень (math.Sqrt(float64(n))).

func TestSqrtInt(t *testing.T) {
	tests := []struct {
		n      int
		want   float64
		hasErr bool
	}{
		{4, 2, false},
		{9, 3, false},
		{-1, 0, true},
	}

	for _, tt := range tests {
		got, err := SqrtInt(tt.n)
		if tt.hasErr {
			var ne NegativeError
			if !errors.As(err, &ne) {
				t.Errorf("expected NegativeError for %d; got %v", tt.n, err)
			}
		} else if got != tt.want {
			t.Errorf("SqrtInt(%d) = %v; want %v", tt.n, got, tt.want)
		}
	}
}
