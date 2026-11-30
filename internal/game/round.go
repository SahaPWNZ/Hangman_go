package game

import (
	"slices"
	"strings"
	"unicode"
)

const MaxMistakes = 6

type GuessResult uint8

const (
	InvalidGuess GuessResult = iota
	RepeatedGuess
	Miss
	Hit
	RoundOver
)

type Round struct {
	word        []rune
	mask        []rune
	usedLetters map[rune]bool
	mistakes    int
}

func NewRound(word string) *Round {
	letters := []rune(word)
	mask := make([]rune, len(letters))
	for i := range mask {
		mask[i] = '*'
	}
	return &Round{
		word:        letters,
		mask:        mask,
		usedLetters: make(map[rune]bool),
	}
}

func (r *Round) Guess(input string) GuessResult {
	if r.Finished() {
		return RoundOver
	}

	letters := []rune(strings.ToLower(strings.TrimSpace(input)))
	if len(letters) != 1 || !IsCyrillicLetter(letters[0]) {
		return InvalidGuess
	}

	letter := letters[0]
	if r.usedLetters[letter] {
		return RepeatedGuess
	}
	r.usedLetters[letter] = true

	found := false
	for i, current := range r.word {
		if current == letter {
			r.mask[i] = letter
			found = true
		}
	}
	if found {
		return Hit
	}

	r.mistakes++
	return Miss
}

func (r *Round) MaskedWord() string {
	return string(r.mask)
}

func (r *Round) Mistakes() int {
	return r.mistakes
}

func (r *Round) Won() bool {
	return slices.Equal(r.mask, r.word)
}

func (r *Round) Finished() bool {
	return r.mistakes >= MaxMistakes || r.Won()
}

func IsCyrillicLetter(letter rune) bool {
	return unicode.IsLetter(letter) && unicode.Is(unicode.Cyrillic, letter)
}
