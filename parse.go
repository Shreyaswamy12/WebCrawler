package main

import (
	"bytes"
	"strings"
	"unicode"

	"golang.org/x/net/html"
)

func readWords(letter []byte, wordLimit int) []string {
	words := []string{}
	reader := html.NewTokenizer(bytes.NewReader(letter))
	insideMargin := false

	for len(words) < wordLimit {
		piece := reader.Next()
		if piece == html.ErrorToken {
			break
		}

		switch piece {
		case html.StartTagToken:
			tagName := reader.Token().Data
			insideMargin = tagName == "script" || tagName == "style"
		case html.EndTagToken:
			insideMargin = false
		case html.TextToken:
			if insideMargin {
				continue
			}
			for _, rawWord := range strings.Fields(reader.Token().Data) {
				word := strings.ToLower(strings.TrimFunc(rawWord, func(r rune) bool {
					return !unicode.IsLetter(r) && !unicode.IsDigit(r) //if not letter and not digit then return to func and it gets trimmed
				}))
				if word != "" && len(words) < wordLimit {
					words = append(words, word)
				}
			}
		}
	}
	return words
}
