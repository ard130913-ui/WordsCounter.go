package main

import (
	languages "WordsCounter/languages"
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type Language interface {
	GetName() string
	GetCount() int
	IncreaseCountIfRuneIsLanguage(r rune)
}

var allLanguages []Language = []Language{
	&languages.EnglishLanguage{Name: "Английский", Count: 0},
	&languages.RussianLanguage{Name: "Русский", Count: 0},
	&languages.Greecelanguage{Name: "Греческий", Count: 0},
}

func main() {

	var input string
	if len(os.Args) > 1 {
		data, err := os.ReadFile(os.Args[1])
		if err != nil {
			log.Fatal(err)
		}
		input = string(data)
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		fmt.Print(" 🌜 Введите текст 🌛: ")

		if scanner.Scan() {
			input = scanner.Text()
		}
	}

	var runes []rune = []rune(input)
	for _, r := range runes {
		for _, lang := range allLanguages {
			lang.IncreaseCountIfRuneIsLanguage(r)
		}
		// if r >= 1072 && r <= 1103 || r >= 1040 && r <= 1071 {
		// 	russianletters++
		// }
		// if r >= 913 && r <= 921 || r >= 945 && r <= 969 {
		// 	greeceletters++
		// }
	}
	fmt.Println()
	for _, lang := range allLanguages {
		fmt.Printf("%s : %d\n", lang.GetName(), lang.GetCount())
	}
	commaCount := strings.Count(input, ",")
	dotCount := strings.Count(input, ".")
	words := strings.Fields(input)
	count := len(words)
	fmt.Printf("В вашем тексте :%d слов\n", count)
	fmt.Printf("Запятых : %d\n", commaCount)
	fmt.Printf("Точек : %d\n", dotCount)

}
