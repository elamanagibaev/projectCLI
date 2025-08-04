package logics

import (
	"regexp"
	"strings"
)

var templatePattern = regexp.MustCompile(`\([a-z]+,[^()]*\)`)

func FixPunctuationSpacing(text string) string {

	placeholders := []string{}
	text = templatePattern.ReplaceAllStringFunc(text, func(m string) string {
		placeholders = append(placeholders, m)
		return "<<TEMPLATE_PLACEHOLDER>>"
	})

	text = regexp.MustCompile(`(\s*\.\s*){2,}`).ReplaceAllString(text, "...")

	text = regexp.MustCompile(`([!?])\s+([!?])`).ReplaceAllString(text, "$1$2")

	text = regexp.MustCompile(`\s+([,.!?;:])`).ReplaceAllString(text, "$1")

	text = regexp.MustCompile(`([,.!?;:])([^\s\p{P}])`).ReplaceAllString(text, "$1 $2")

	text = regexp.MustCompile(`\s*'\s*`).ReplaceAllString(text, "'")
	text = regexp.MustCompile(`an'`).ReplaceAllString(text, "an '")
	text = regexp.MustCompile(`a'`).ReplaceAllString(text, "a '")
	text = regexp.MustCompile(`'\s*([a-zA-Z])`).ReplaceAllString(text, "'$1")
	text = regexp.MustCompile(`([a-zA-Z])\s*'`).ReplaceAllString(text, "$1'")
	text = regexp.MustCompile(`'([^']+)'(\w)`).ReplaceAllString(text, "'$1' $2")
	text = regexp.MustCompile(`'([^'])'`).ReplaceAllString(text, "'$1'")

	for _, val := range placeholders {
		text = strings.Replace(text, "<<TEMPLATE_PLACEHOLDER>>", val, 1)
	}

	return strings.TrimSpace(text)
}

var punctRE = regexp.MustCompile(`^([^\w']*)([\w']+)([^\w']*)$`)

func CleanWord(word string) (base, punct string) {
	matches := punctRE.FindStringSubmatch(word)
	if matches == nil {
		return word, ""
	}
	return matches[2], matches[1] + matches[3]
}
