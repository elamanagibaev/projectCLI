package logics

import (
	"regexp"
	"strconv"
	"strings"
)

var commandPattern = regexp.MustCompile(`^\((up|low|cap|hex|bin)(?:,(-?\w+))?\)$`)

func ParseCommand(word string) (cmd string, count int, ok bool) {
	match := commandPattern.FindStringSubmatch(word)
	if match == nil {
		return "", 0, false
	}

	cmd = match[1]
	count = 1

	if match[2] != "" {
		n, err := strconv.Atoi(match[2])
		if err != nil || n <= 0 {
			return "", 0, false
		}
		count = n
	}

	return cmd, count, true
}

func ApplyTemplate(words []string, template string) []string {
	cmd, count, ok := ParseCommand(template)
	if !ok || count <= 0 {
		words = append(words, template)
		return append(words, template)
	}

	start := max(len(words)-count, 0)

	for i := start; i < len(words); i++ {
		base, punct := CleanWord(words[i])
		switch cmd {
		case "up":
			base = strings.ToUpper(base)
		case "low":
			base = strings.ToLower(base)
		case "cap":
			if len(base) > 0 {
				base = strings.ToUpper(string(base[0])) + strings.ToLower(base[1:])
			}
		}
		words[i] = base + punct
	}
	return words
}
