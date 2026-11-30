package main

import (
	"fmt"
	"os"
)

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
