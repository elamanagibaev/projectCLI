package logics

import (
	"strconv"
)

func HandleHex(word string) string {
	base, punct := CleanWord(word)
	n, err := strconv.ParseInt(base, 16, 64)
	if err != nil {
		return word
	}
	return strconv.FormatInt(n, 10) + punct
}

func HandleBin(word string) string {
	base, punct := CleanWord(word)
	n, err := strconv.ParseInt(base, 2, 64)
	if err != nil {
		return word
	}
	return strconv.FormatInt(n, 10) + punct
}
