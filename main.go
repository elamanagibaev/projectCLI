package main

import (
	"fmt"
	"log"
	"os"
	"projectOne/logics"
	"strings"
)

func main() {
	args := os.Args[1:]

	if len(args) != 2 {
		fmt.Println("Использование: go run . input.txt output.txt")
		os.Exit(1)
	}

	inputPath := strings.TrimSpace(args[0])
	outputPath := strings.TrimSpace(args[1])

	if inputPath == "" || outputPath == "" {
		fmt.Println("Ошибка: пустые пути недопустимы.")
		os.Exit(1)
	}

	data, err := os.ReadFile(inputPath)
	if err != nil {
		log.Fatalf("Ошибка при чтении файла %s: %v", inputPath, err)
	}

	lines := strings.Split(string(data), "\n")
	var result []string

	for _, line := range lines {
		processed := logics.ProcessLine(line)
		result = append(result, processed)
	}

	err = os.WriteFile(outputPath, []byte(strings.Join(result, "\n")), 0644)
	if err != nil {
		log.Fatalf("Ошибка при записи файла %s: %v", outputPath, err)
	}

	fmt.Println("Файл успешно обработан.")
}
