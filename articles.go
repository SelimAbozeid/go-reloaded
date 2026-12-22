package main

import "unicode"

func FixArticles(words []string) {
	for i := 0; i < len(words)-1; i++ {
		if words[i] != "a" && words[i] != "A" {
			continue
		}

		next := nextWord(words, i)

		if next >= 0 && startsWithVowelOrH(words[next]) {
			if words[i] == "a" {
				words[i] = "an"
			} else {
				words[i] = "An"
			}
		}
	}
}

func startsWithVowelOrH(nextWord string) bool {
	for _, r := range nextWord {
		if unicode.IsLetter(r) {
			lower := unicode.ToLower(r)
			return lower == 'a' || lower == 'e' || lower == 'i' || lower == 'o' || lower == 'u' || lower == 'h'
		}
	}
	return false
}
