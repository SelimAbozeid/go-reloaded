package main

import (
	"strconv"
	"strings"
	"unicode"
)

func ApplyTransformations(tokens []string) []string {
	var out []string

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]

		switch tok {
		case "(hex)":
			if last := lastWord(out); last >= 0 {
				out[last] = toDecimal(out[last], 16)
			}
		case "(bin)":
			if last := lastWord(out); last >= 0 {
				out[last] = toDecimal(out[last], 2)
			}
		case "(up)":
			if last := lastWord(out); last >= 0 {
				out[last] = strings.ToUpper(out[last])
			}
		case "(low)":
			if last := lastWord(out); last >= 0 {
				out[last] = strings.ToLower(out[last])
			}
		case "(cap)":
			if last := lastWord(out); last >= 0 {
				out[last] = capFirst(out[last])
			}
		case "(up,", "(low,", "(cap,":
			if i+1 < len(tokens) && strings.HasSuffix(tokens[i+1], ")") {
				numStr := strings.TrimSuffix(tokens[i+1], ")")
				n, err := strconv.Atoi(numStr)
				if err == nil && n > 0 {
					mode := strings.TrimSuffix(strings.TrimPrefix(tok, "("), ",")

					count := 0
					for j := len(out) - 1; j >= 0 && count < n; j-- {
						if out[j] == "\n" {
							continue
						}
						switch mode {
						case "up":
							out[j] = strings.ToUpper(out[j])
						case "low":
							out[j] = strings.ToLower(out[j])
						case "cap":
							out[j] = capFirst(out[j])
						}
						count++
					}
					i++
					continue
				}
			}
			out = append(out, tok)
		default:
			out = append(out, tok)
		}
	}

	return out
}

func toDecimal(s string, base int) string {
	val, err := strconv.ParseInt(s, base, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(val, 10)
}

func capFirst(s string) string {
	runes := []rune(strings.ToLower(s))
	for i, r := range runes {
		if unicode.IsLetter(r) {
			runes[i] = unicode.ToUpper(r)
			break
		}
	}
	return string(runes)
}
