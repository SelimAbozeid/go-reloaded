package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run . <input.txt> <output.txt>")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading file:", err)
		os.Exit(1)
	}

	result := ProcessText(string(data))

	err = os.WriteFile(outputFile, []byte(result), 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error writing file:", err)
		os.Exit(1)
	}
}

func ProcessText(input string) string {
	words := splitWords(input)

	words = ApplyTransformations(words)
	words = FormatSingleQuotes(words)
	FixArticles(words)

	text := joinWords(words)

	return FormatPunctuation(text)
}

func splitWords(text string) []string {
	var words []string

	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if i > 0 {
			words = append(words, "\n")
		}
		words = append(words, strings.Fields(line)...)
	}

	return words
}

func joinWords(words []string) string {
	text := strings.Join(words, " ")

	text = strings.ReplaceAll(text, " \n", "\n")
	text = strings.ReplaceAll(text, "\n ", "\n")

	return text
}

func lastWord(words []string) int {
	for i := len(words) - 1; i >= 0; i-- {
		if words[i] != "\n" {
			return i
		}
	}
	return -1
}

func nextWord(words []string, i int) int {
	for j := i + 1; j < len(words); j++ {
		if words[j] != "\n" {
			return j
		}
	}
	return -1
}
