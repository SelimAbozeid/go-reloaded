# go-reloaded

A command-line text formatter written in Go, using only the standard library. It reads a text file, applies the editing commands written inside the text, fixes punctuation, single quotes and articles, and writes the result to a new file.

## Usage

```bash
go run . <input.txt> <output.txt>
```

For example, using a sample file:

```bash
go run . sample.txt result.txt
```

## Features

### Inline commands

A command applies to the word before it and is removed from the output.

| Command | Effect | Example | Result |
|---|---|---|---|
| `(hex)` | Hexadecimal to decimal | `1E (hex) files` | `30 files` |
| `(bin)` | Binary to decimal | `10 (bin) years` | `2 years` |
| `(up)` | Uppercase | `go (up) now` | `GO now` |
| `(low)` | Lowercase | `SHOUT (low)` | `shout` |
| `(cap)` | Capitalize | `the bridge (cap)` | `the Bridge` |

`(up)`, `(low)` and `(cap)` also accept a number, to apply to several previous words:

```text
so exciting (up, 2)  ->  SO EXCITING
```

### Automatic formatting

- **Punctuation:** `.` `,` `!` `?` `:` `;` are attached to the previous word and followed by a space. Groups such as `...` and `!?` stay together.
- **Single quotes:** `' apple '` becomes `'apple'`.
- **Articles:** `a` becomes `an` when the next word starts with a vowel (`a`, `e`, `i`, `o`, `u`) or `h`.
- **Line breaks:** the line structure of the input is preserved. Repeated spaces are collapsed into one.

## Example

Input:

```text
it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom
Simply add 42 (hex) and 10 (bin) and you will see the result is 68.
Punctuation tests are ... kinda boring ,what do you think ?
```

Output:

```text
It was the best of times, it was the worst of TIMES, it was the age of wisdom
Simply add 66 and 2 and you will see the result is 68.
Punctuation tests are... kinda boring, what do you think?
```

## How it works

1. Split the text into words, keeping each line break as its own item.
2. Apply the inline commands.
3. Attach single quotes to the words they surround.
4. Fix `a` / `an`.
5. Join the words back together and format the punctuation.

## Project structure

| File | Responsibility |
|---|---|
| `main.go` | Reads and writes files, runs the processing steps, splits and joins words |
| `transform.go` | Inline commands and number conversion |
| `punctuation.go` | Single quotes and punctuation spacing |
| `articles.go` | `a` / `an` correction |

## Known limitations

- Decimals and times are split by the punctuation rule: `3.14` becomes `3. 14`, and `10:30` becomes `10: 30`.
- The `a` / `an` rule looks at the first letter, not the pronunciation, so `a university` becomes `an university`.
- In numbered commands, a punctuation mark separated by spaces counts as a word.
