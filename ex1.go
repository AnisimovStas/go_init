package main

func Sum(nums []int) int {
	res := 0
	for _, v := range nums {
		res += v
	}

	return res
}

func IsPalindrome(str string) bool {
	runes := []rune(str)
	half := len(runes) / 2
	i := 0
	j := len(runes) - 1
	for i < half {
		if runes[i] != runes[j] {
			return false
		}
		i++
		j--
	}

	return true
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

type Counter struct {
	Value int
}

func (c *Counter) Increment() {
	c.Value++
}

func Average(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range nums {
		sum += v
	}
	return sum / float64(len(nums))
}
