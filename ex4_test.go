package main

import (
	"encoding/json"
	"testing"
)

//🧩 3. JSON сериализация структуры

// Описание:
// Создай структуру:
type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

//и функцию:
// func ToJSON(u User) string
//которая возвращает JSON-представление (через encoding/json).

func ToJSON(u User) string {
	data, err := json.Marshal(u)
	if err != nil {
		return ""
	}
	return string(data)
}
func TestToJSON(t *testing.T) {
	tests := []struct {
		user User
		want string
	}{
		{User{"Tim", 25}, `{"name":"Tim","age":25}`},
		{User{"Alice", 0}, `{"name":"Alice","age":0}`},
		{User{"", 10}, `{"name":"","age":10}`},
	}

	for _, tt := range tests {
		got := ToJSON(tt.user)
		if got != tt.want {
			t.Errorf("ToJSON(%v) = %v; want %v", tt.user, got, tt.want)
		}
		println(got)
	}
}
