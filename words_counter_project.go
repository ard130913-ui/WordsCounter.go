package main

import (
	"fmt"
	"strings"
)

func main() {
	var text string
	fmt.Println("Введите свой текст")
	fmt.Scan(&text)
	words := strings.Fields(text)
	count := len(words)
	fmt.Printf("Привет , в вашем тексте %d слов . \n ", count)
}
