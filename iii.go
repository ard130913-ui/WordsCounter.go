package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	var input string
	if len(os.Args) > 1 {
		data, err := os.ReadFile(os.Args)
		if err != nil {
			log.Fatal(err)
		}
		input = string(data)
		fmt.Println("Файл успешно считан.")
	} else {
		// Если файл не передан — запрашиваем ввод с клавиатуры
		scanner := bufio.NewScanner(os.Stdin)
		fmt.Print("Введите текст (без шуточек): ")
		if scanner.Scan() {
			input = scanner.Text()
		} else {
			log.Fatal("Ошибка при вводе текста")
		}
	}

	// Остальная логика обработки (осталась без изменений)
	commaCount := strings.Count(input, ",")
	dotCount := strings.Count(input, ".")
	words := strings.Fields(input)
	count := len(words)

	fmt.Printf("В вашем тексте %d слов\n", count)
	fmt.Printf("Запятых: %d\n", commaCount)
	fmt.Printf("Точек: %d\n", dotCount)
}
