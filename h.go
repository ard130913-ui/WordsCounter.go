package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "Go — отличный язык программирования для задач"

	// Разбиваем строку по пробелам и считаем элементы
	words := strings.Fields(text)
	count := len(words)

	fmt.Printf("Количество слов: %d\n", count)
}
