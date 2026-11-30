package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"awesomeProject/internal/game"
)

func readWords(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var words []string
	scanner := bufio.NewScanner(file)
	line := 0
	for scanner.Scan() {
		line++
		word := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if word == "" {
			continue
		}
		for _, letter := range word {
			if !game.IsCyrillicLetter(letter) {
				return nil, fmt.Errorf("строка %d содержит символ вне кириллического алфавита: %q", line, letter)
			}
		}
		words = append(words, word)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if len(words) == 0 {
		return nil, errors.New("словарь пуст")
	}
	return words, nil
}
