package main

import (
	"bufio"
	"fmt"
	"io"
	"math/rand/v2"
	"strings"

	"awesomeProject/internal/game"
)

func run(input io.Reader, words []string) error {
	scanner := bufio.NewScanner(input)
	for {
		fmt.Println("s — новая игра, q — выход")
		if !scanner.Scan() {
			return scanner.Err()
		}

		switch strings.ToLower(strings.TrimSpace(scanner.Text())) {
		case "s":
			word := words[rand.IntN(len(words))]
			if !playRound(scanner, word) {
				return scanner.Err()
			}
		case "q":
			return nil
		default:
			fmt.Println("Неизвестная команда")
		}
	}
}

func playRound(scanner *bufio.Scanner, word string) bool {
	round := game.NewRound(word)
	for !round.Finished() {
		fmt.Println()
		printGallows(round.Mistakes())
		fmt.Println("Слово:", round.MaskedWord())
		fmt.Println("Ошибки:", fmt.Sprintf("%d/%d", round.Mistakes(), game.MaxMistakes))
		fmt.Println("Введите букву кириллицей:")
		if !scanner.Scan() {
			return false
		}

		switch round.Guess(scanner.Text()) {
		case game.InvalidGuess:
			fmt.Println("Введите одну букву кириллицей. Повторите ввод.")
		case game.RepeatedGuess:
			fmt.Println("Вы уже вводили эту букву")
		case game.Miss:
			fmt.Println("Такой буквы нет")
		}
	}

	if round.Won() {
		fmt.Println("Победа! Вы угадали слово:", word)
		return true
	}

	fmt.Println()
	printGallows(round.Mistakes())
	fmt.Println("Ошибки:", fmt.Sprintf("%d/%d", round.Mistakes(), game.MaxMistakes))
	fmt.Println("Поражение. Загаданное слово:", word)
	return true
}

func printGallows(mistakes int) {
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
	frame := fmt.Sprintf(" +---+\n |   |\n %s   |\n%s%s%s  |\n%s %s  |\n     |\n=======",
		parts[head], parts[leftArm], parts[torso], parts[rightArm], parts[leftLeg], parts[rightLeg])
	fmt.Println(frame)
}
