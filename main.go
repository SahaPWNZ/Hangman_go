package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	words, err := readWords("dictionary.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	for index, word := range words {
		fmt.Println(index, word)
	}
	//старт игры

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

	return words, nil
}
