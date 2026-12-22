package main

func FormatSingleQuotes(words []string) []string {
	var result []string
	inQuote := false

	for i := 0; i < len(words); i++ {
		if words[i] == "'" {
			next := nextWord(words, i)
			last := lastWord(result)

			if !inQuote && next >= 0 {
				words[next] = "'" + words[next]
				inQuote = true
			} else if inQuote && last >= 0 {
				result[last] = result[last] + "'"
				inQuote = false
			}
			continue
		}
		result = append(result, words[i])
	}

	return result
}

func isPunct(r rune) bool {
	return r == '.' || r == ',' || r == '!' || r == '?' || r == ':' || r == ';'
}

func FormatPunctuation(text string) string {
	runes := []rune(text)
	var out []rune

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if isPunct(r) {
			if len(out) > 0 && out[len(out)-1] == ' ' {
				out = out[:len(out)-1]
			}
			out = append(out, r)

			if i+1 < len(runes) && !isPunct(runes[i+1]) && runes[i+1] != ' ' && runes[i+1] != '\n' && runes[i+1] != '\'' {
				out = append(out, ' ')
			}
		} else if r == ' ' {
			if len(out) > 0 && out[len(out)-1] != ' ' {
				out = append(out, ' ')
			}
		} else {
			out = append(out, r)
		}
	}

	return string(out)
}
