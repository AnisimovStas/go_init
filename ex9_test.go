package main

import "testing"

// 🧩 3. Указатели и изменение переменной
// Описание:
// Напиши функцию
// func Increment(p *int)
// которая увеличивает значение, на которое указывает указатель, на 1.
// Если p == nil, функция ничего не делает.

func Increment(p *int) {
	if p != nil {
		*p++
	}

}
func TestIncrement(t *testing.T) {
	tests := []struct {
		val     *int
		wantVal int
	}{
		{func() *int { v := 5; return &v }(), 6},
		{func() *int { v := 0; return &v }(), 1},
		{nil, 0},
	}

	for _, tt := range tests {
		Increment(tt.val)
		if tt.val != nil && *tt.val != tt.wantVal {
			t.Errorf("expected %d, got %d", tt.wantVal, *tt.val)
		}
	}
}
