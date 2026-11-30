package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"unicode"
)

const maxMistakes = 6

func main() {
	words, err := readWords("dictionary.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка загрузки словаря:", err)
		os.Exit(1)
	}

	if err := run(os.Stdin, os.Stdout, words); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка чтения ввода:", err)
		os.Exit(1)
	}
}

func run(input io.Reader, output io.Writer, words []string) error {
	scanner := bufio.NewScanner(input)
	for {
		fmt.Fprintln(output, "s — новая игра, q — выход")
		if !scanner.Scan() {
			return scanner.Err()
		}

		switch strings.ToLower(strings.TrimSpace(scanner.Text())) {
		case "s":
			word := words[rand.IntN(len(words))]
			if !playRound(scanner, output, word) {
				return scanner.Err()
			}
		case "q":
			return nil
		default:
			fmt.Fprintln(output, "Неизвестная команда")
		}
	}
}

func playRound(scanner *bufio.Scanner, output io.Writer, word string) bool {
	letters := []rune(word)
	masked := maskWord(len(letters))
	usedLetters := make(map[rune]bool)

	mistakes := 0
	for mistakes < maxMistakes {
		fmt.Fprintln(output)
		printGallows(output, mistakes)
		fmt.Fprintf(output, "Слово: %s\nОшибки: %d/%d\n", string(masked), mistakes, maxMistakes)
		fmt.Fprintln(output, "Введите букву кириллицей:")
		if !scanner.Scan() {
			return false
		}

		letter, err := parseLetter(scanner.Text())
		if err != nil {
			fmt.Fprintln(output, err)
			continue
		}

		if usedLetters[letter] {
			fmt.Fprintln(output, "Вы уже вводили эту букву")
			continue
		}
		usedLetters[letter] = true

		found := false
		for i, current := range letters {
			if current == letter {
				masked[i] = letter
				found = true
			}
		}
		if !found {
			mistakes++
			fmt.Fprintln(output, "Такой буквы нет")
			continue
		}

		if string(masked) == word {
			fmt.Fprintf(output, "Победа! Вы угадали слово: %s\n", word)
			return true
		}
	}

	fmt.Fprintln(output)
	printGallows(output, mistakes)
	fmt.Fprintf(output, "Ошибки: %d/%d\n", mistakes, maxMistakes)
	fmt.Fprintf(output, "Поражение. Загаданное слово: %s\n", word)
	return true
}

func parseLetter(input string) (rune, error) {
	letters := []rune(strings.ToLower(strings.TrimSpace(input)))
	if len(letters) != 1 || !isCyrillicLetter(letters[0]) {
		return 0, errors.New("Введите одну букву кириллицей. Повторите ввод.")
	}
	return letters[0], nil
}

func isCyrillicLetter(letter rune) bool {
	return unicode.IsLetter(letter) && unicode.Is(unicode.Cyrillic, letter)
}

func maskWord(length int) []rune {
	masked := make([]rune, length)
	for i := range masked {
		masked[i] = '*'
	}
	return masked
}

func printGallows(output io.Writer, mistakes int) {
	parts := [maxMistakes]string{"O", "|", "/", "\\", "/", "\\"}
	for i := mistakes; i < len(parts); i++ {
		parts[i] = " "
	}
	fmt.Fprintf(output, " +---+\n |   |\n %s   |\n%s%s%s  |\n%s %s  |\n     |\n=======\n",
		parts[0], parts[2], parts[1], parts[3], parts[4], parts[5])
}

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
			if !isCyrillicLetter(letter) {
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
