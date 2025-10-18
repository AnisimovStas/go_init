package main

import (
	"slices"
	"testing"
)

// 🧩 5. Слайсы: фильтрация чётных чисел (через append)
// Описание:
// Напиши функцию:
// func FilterEven(nums []int) []int
// которая возвращает новый слайс, содержащий только чётные числа.
func FilterEven(nums []int) []int {
	var res []int

	for _, v := range nums {
		if v%2 == 0 {
			res = append(res, v)
		}
	}
	return res
}
func TestFilterEven(t *testing.T) {
	tests := []struct {
		in, want []int
	}{
		{[]int{1, 2, 3, 4}, []int{2, 4}},
		{[]int{5, 7, 9}, []int{}},
		{[]int{}, []int{}},
	}

	for _, tt := range tests {
		got := FilterEven(tt.in)
		if !slices.Equal(got, tt.want) {
			t.Errorf("FilterEven(%v) = %v; want %v", tt.in, got, tt.want)
		}
	}
}
