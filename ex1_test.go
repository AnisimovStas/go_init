package main

import "testing"

func TestSum(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"simple", []int{1, 2, 3}, 6},
		{"withNegatives", []int{-1, 5, -4}, 0},
		{"empty", []int{}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Sum(tt.nums)
			if got != tt.want {
				t.Errorf("Sum(%v) = %v; want %v", tt.nums, got, tt.want)
			}
		})
	}
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"level", true},
		{"abc", false},
		{"", true},
	}

	for _, tt := range tests {
		got := IsPalindrome(tt.input)
		if got != tt.want {
			t.Errorf("IsPalindrome(%q) = %v; want %v", tt.input, got, tt.want)
		}
	}
}

func TestRectangleArea(t *testing.T) {
	tests := []struct {
		rect Rectangle
		want float64
	}{
		{Rectangle{2, 3}, 6},
		{Rectangle{5, 5}, 25},
		{Rectangle{0, 10}, 0},
	}

	for _, tt := range tests {
		got := tt.rect.Area()
		if got != tt.want {
			t.Errorf("Area(%v) = %v; want %v", tt.rect, got, tt.want)
		}
	}
}

func TestCounterIncrement(t *testing.T) {
	tests := []struct {
		start int
		steps int
		want  int
	}{
		{0, 3, 3},
		{10, 0, 10},
		{-1, 2, 1},
	}

	for _, tt := range tests {
		c := &Counter{Value: tt.start}
		for i := 0; i < tt.steps; i++ {
			c.Increment()
		}
		if c.Value != tt.want {
			t.Errorf("after %d steps: got %v; want %v", tt.steps, c.Value, tt.want)
		}
	}
}

func TestAverage(t *testing.T) {
	tests := []struct {
		nums []float64
		want float64
	}{
		{[]float64{1, 2, 3}, 2},
		{[]float64{10, 0}, 5},
		{[]float64{}, 0},
	}

	for _, tt := range tests {
		got := Average(tt.nums)
		if got != tt.want {
			t.Errorf("Average(%v) = %v; want %v", tt.nums, got, tt.want)
		}
	}
}
