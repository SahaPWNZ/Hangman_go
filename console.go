package main

import (
	"bufio"
	"fmt"
	"io"
	"math/rand/v2"
	"strings"

	"awesomeProject/internal/game"
)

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
	round := game.NewRound(word)
	for !round.Finished() {
		fmt.Fprintln(output)
		printGallows(output, round.Mistakes())
		fmt.Fprintf(output, "Слово: %s\nОшибки: %d/%d\n", round.MaskedWord(), round.Mistakes(), game.MaxMistakes)
		fmt.Fprintln(output, "Введите букву кириллицей:")
		if !scanner.Scan() {
			return false
		}

		switch round.Guess(scanner.Text()) {
		case game.InvalidGuess:
			fmt.Fprintln(output, "Введите одну букву кириллицей. Повторите ввод.")
		case game.RepeatedGuess:
			fmt.Fprintln(output, "Вы уже вводили эту букву")
		case game.Miss:
			fmt.Fprintln(output, "Такой буквы нет")
		}
	}

	if round.Won() {
		fmt.Fprintf(output, "Победа! Вы угадали слово: %s\n", word)
		return true
	}

	fmt.Fprintln(output)
	printGallows(output, round.Mistakes())
	fmt.Fprintf(output, "Ошибки: %d/%d\n", round.Mistakes(), game.MaxMistakes)
	fmt.Fprintf(output, "Поражение. Загаданное слово: %s\n", word)
	return true
}

func printGallows(output io.Writer, mistakes int) {
	const (
		head = iota
		torso
		leftArm
		rightArm
		leftLeg
		rightLeg
	)
	parts := [game.MaxMistakes]string{"O", "|", "/", "\\", "/", "\\"}
	for i := mistakes; i < len(parts); i++ {
		parts[i] = " "
	}
	fmt.Fprintf(output, " +---+\n |   |\n %s   |\n%s%s%s  |\n%s %s  |\n     |\n=======\n",
		parts[head], parts[leftArm], parts[torso], parts[rightArm], parts[leftLeg], parts[rightLeg])
}
