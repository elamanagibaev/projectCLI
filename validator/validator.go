package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
)

type TestCase struct {
	Name     string `json:"name"`
	Input    string `json:"input"`
	Expected string `json:"expected"`
}

func mustReadFile(filename string) []byte {
	data, err := os.ReadFile(filename)
	if err != nil {
		log.Fatalf("Не удалось прочитать файл %s: %v", filename, err)
	}
	return data
}

func mustUnmarshal(data []byte) []TestCase {
	var testCases []TestCase
	if err := json.Unmarshal(data, &testCases); err != nil {
		log.Fatalf("Ошибка при разборе JSON: %v", err)
	}
	return testCases
}

func writeToFile(filename, content string) {
	if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
		log.Fatalf("Ошибка записи в файл %s: %v", filename, err)
	}
}

func runProgram(inputFile, outputFile string) string {
	cmd := exec.Command("go", "run", ".", inputFile, outputFile)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		log.Printf("Ошибка запуска программы: %v\nstderr: %s", err, stderr.String())
		return stderr.String()
	}
	return ""
}

func compareOutput(outputFile, expected string) (bool, string) {
	actualBytes, err := os.ReadFile(outputFile)
	if err != nil {
		return false, fmt.Sprintf("Ошибка чтения выходного файла: %v", err)
	}
	actual := string(actualBytes)

	if actual != expected {
		return false, fmt.Sprintf("Ожидалось:\n%s\nПолучено:\n%s\n", expected, actual)
	}
	return true, ""
}

func main() {
	data := mustReadFile("validator/test_cases.json")
	testCases := mustUnmarshal(data)

	var passed, failed int

	for i, tc := range testCases {
		fmt.Printf("Запуск теста №%d %s:\n", i+1, tc.Name)

		writeToFile("input_test.txt", tc.Input)
		runProgram("input_test.txt", "output_test.txt")

		ok, diff := compareOutput("output_test.txt", tc.Expected)
		if ok {
			passed++
			fmt.Printf("✅ Тест пройден.\n\n")
		} else {
			failed++
			fmt.Println("❌ Тест провален.")
			fmt.Println(diff)
		}
	}

	fmt.Printf("\nВсего тестов: %d, успешных: %d, проваленных: %d\n", len(testCases), passed, failed)
	if failed == 0 {
		fmt.Println("🎉 Все тесты пройдены успешно!")
	} else {
		fmt.Println("🚨 Некоторые тесты провалены.")
	}
}
