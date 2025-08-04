package logics

import "strings"

func ProcessLine(line string) string {
	words := strings.Fields(line)
	var result []string
	i := 0

	for i < len(words) {
		word := words[i]

		cmd, count, ok := ParseCommand(word)
		if ok {
			if count <= 0 {

				i++
				continue
			}
			if cmd == "hex" || cmd == "bin" {
				if len(result) > 0 {
					last := result[len(result)-1]
					if cmd == "hex" {
						result[len(result)-1] = HandleHex(last)
					} else {
						result[len(result)-1] = HandleBin(last)
					}
				}
				i++
				continue
			}
			result = ApplyTemplate(result, word)
			i++
			continue
		}
		if commandPattern.MatchString(word) {
			if strings.HasPrefix(word, "(up,") || strings.HasPrefix(word, "(low,") || strings.HasPrefix(word, "(cap,") {
				_, _, ok := ParseCommand(word)
				if !ok && (strings.Contains(word, ",0") || strings.Contains(word, ",-")) {
					i++
					continue
				}
			}
			result = append(result, word)
			i++
			continue
		}
		if IsArticleA(word) && i+1 < len(words) {
			next := words[i+1]
			result = append(result, HandleArticle(word, next))
			i++
			continue
		}
		result = append(result, word)
		i++
		continue
	}
	return FixPunctuationSpacing(strings.Join(result, " "))
}
