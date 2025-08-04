package logics

import "strings"

func IsArticleA(word string) bool {
	return word == "a" || word == "an"
}

func HandleArticle(article, next string) string {
	vowels := "aeiouhAEIOUH"
	cleanNext := strings.Trim(next, `"'`)

	if cleanNext == "a" || cleanNext == "an" {
		return article
	}
	if len(cleanNext) > 0 && strings.ContainsRune(vowels, rune(cleanNext[0])) {
		return "an"
	}
	return article
}
