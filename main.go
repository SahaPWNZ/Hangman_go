package main

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand"
	"os"
)

func main() {
	words, err := readWords("dictionary.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	for {
		fmt.Println("s - новая игра, q - выход")

		var command string
		if _, err := fmt.Scan(&command); err != nil {
			fmt.Println(err)
			return
		}

		switch command {
		case "s":
			startGame(words)
		case "q":
			return
		default:
			fmt.Println("Неизвестная команда")
		}
	}
}

func startGame(words []string) {
	fmt.Println("Игра началась")

	word := words[rand.Intn(len(words))]

	fmt.Println("Загаданое слово: ", word)
	//функция масикрования
	//цикл игровой -> вывод старта виселицы -> ввод буквы -> показывать ошибка или нет

}

func readWords(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	words := make([]string, 0, 100)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		words = append(words, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if len(words) == 0 {
		fmt.Println("Словарь пуст")
		return nil, errors.New("dictionary is empty")
	}
	return words, nil
}
