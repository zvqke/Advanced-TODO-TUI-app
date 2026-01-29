package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// GetUserInput reads a line of input using bufio
func GetUserInput(prompt string) (string, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(prompt)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(input), nil
}

// GetMultiLineInput reads multiple lines until user enters empty line
func GetMultiLineInput(prompt string) (string, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println(prompt)

	var lines []string
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			break
		}
		lines = append(lines, trimmed)
	}

	return strings.Join(lines, " "), nil
}

// GetInputWithDefault reads input with a default value
func GetInputWithDefault(prompt, defaultValue string) (string, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s [%s]: ", prompt, defaultValue)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return defaultValue, nil
	}
	return trimmed, nil
}

// GetChoiceInput reads a single character choice
func GetChoiceInput(prompt string, choices []string) (string, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s (%s): ", prompt, strings.Join(choices, "/"))

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(input), nil
}
