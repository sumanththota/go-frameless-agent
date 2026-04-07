package agent

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

type CalculatorTool struct {}

func (c *CalculatorTool) Name() string {
    return "calculator"
}

func (c *CalculatorTool) Description() string {
    return "A tool for performing calculations."
}

func (c *CalculatorTool) Execute(ctx context.Context, input string) (string, error) {
	parts := strings.Fields(input)
	if len(parts) < 3 {
		return "", fmt.Errorf("invalid input: %s", input)
	}
	operation := parts[1]
	num1, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return "", fmt.Errorf("invalid number: %s", parts[1])
	}
	num2, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return "", fmt.Errorf("invalid number: %s", parts[2])
	}
	var result float64
	switch operation {
	case "+":
		result = num1 + num2
	case "-":
		result = num1 - num2
	case "*":
		result = num1 * num2
	case "/":
		if num2 == 0 {
			return "", fmt.Errorf("division by zero")
		}
		result = num1 / num2
	default:
		return "", fmt.Errorf("invalid operation: %s", operation)
	}
	return fmt.Sprintf("The result of the calculation is: %f", result), nil
}

type WebSearchTool struct {}

func (w *WebSearchTool) Name() string {
    return "web_search"
}

func (w *WebSearchTool) Description() string {
    return "A tool for searching the web."
}

func (w *WebSearchTool) Execute(ctx context.Context, input string) (string, error) {
	return fmt.Sprintf("Search results for '%s': Found relevant information...", input), nil

}

type FileReaderTool struct {}

func (f *FileReaderTool) Name() string {
    return "file_reader"
}

func (f *FileReaderTool) Description() string {
    return "A tool for reading files."
}

func (f *FileReaderTool) Execute(ctx context.Context, input string) (string, error) {
    return fmt.Sprintf("Contents of %s: [simulated file content]", input), nil
}