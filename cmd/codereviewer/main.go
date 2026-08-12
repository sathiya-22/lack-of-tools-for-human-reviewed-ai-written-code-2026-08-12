package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"strconv"
	"strings"
)

// CodeSuggestion represents a single suggestion for the code.
type CodeSuggestion struct {
	LineNumber  int    `json:"line_number"`
	Type        string `json:"type"` // e.g., "bug", "improvement", "security", "style"
	Description string `json:"description"`
	SuggestedFix string `json:"suggested_fix,omitempty"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  code-reviewer review <code_file> <suggestions_file>")
		fmt.Println("  code-reviewer generate <code_file>") // Placeholder for actual AI generation
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "review":
		if len(os.Args) != 4 {
			fmt.Println("Usage: code-reviewer review <code_file> <suggestions_file>")
			os.Exit(1)
		}
		codeFile := os.Args[2]
		suggestionsFile := os.Args[3]
		err := reviewCode(codeFile, suggestionsFile)
		if err != nil {
			fmt.Printf("Error reviewing code: %v\n", err)
			os.Exit(1)
		}
	case "generate":
		if len(os.Args) != 3 {
			fmt.Println("Usage: code-reviewer generate <code_file>")
			os.Exit(1)
		}
		codeFile := os.Args[2]
		err := generateSuggestionsPlaceholder(codeFile)
		if err != nil {
			fmt.Printf("Error generating suggestions: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Println("Unknown command:", command)
		fmt.Println("Usage:")
		fmt.Println("  code-reviewer review <code_file> <suggestions_file>")
		fmt.Println("  code-reviewer generate <code_file>")
		os.Exit(1)
	}
}

func reviewCode(codeFile, suggestionsFile string) error {
	codeBytes, err := ioutil.ReadFile(codeFile)
	if err != nil {
		return fmt.Errorf("failed to read code file %s: %w", codeFile, err)
	}
	codeLines := strings.Split(string(codeBytes), "\n")

	suggestionsBytes, err := ioutil.ReadFile(suggestionsFile)
	if err != nil {
		return fmt.Errorf("failed to read suggestions file %s: %w", suggestionsFile, err)
	}

	var suggestions []CodeSuggestion
	err = json.Unmarshal(suggestionsBytes, &suggestions)
	if err != nil {
		return fmt.Errorf("failed to parse suggestions file %s: %w", suggestionsFile, err)
	}

	fmt.Printf("--- Reviewing %s ---\n", codeFile)

	// Create a map for quick lookup of suggestions by line number
	suggestionsByLine := make(map[int][]CodeSuggestion)
	for _, s := range suggestions {
		suggestionsByLine[s.LineNumber] = append(suggestionsByLine[s.LineNumber], s)
	}

	for i, line := range codeLines {
		lineNumber := i + 1
		fmt.Printf("%s%4d: %s\n", colorGray, lineNumber, line) // Print original line

		if lineSuggestions, ok := suggestionsByLine[lineNumber]; ok {
			for _, s := range lineSuggestions {
				fmt.Printf("%s      [%s] %s%s\n", colorRed, s.Type, s.Description, colorReset)
				if s.SuggestedFix != "" {
					fmt.Printf("%s          Suggested Fix: %s%s\n", colorYellow, s.SuggestedFix, colorReset)
				}
			}
		}
	}
	fmt.Println("--------------------")
	fmt.Printf("Review complete. Found %d suggestions.\n", len(suggestions))
	return nil
}

// generateSuggestionsPlaceholder simulates an AI agent generating suggestions.
// In a real system, this would involve calling an LLM or an agent system.
func generateSuggestionsPlaceholder(codeFile string) error {
	codeBytes, err := ioutil.ReadFile(codeFile)
	if err != nil {
		return fmt.Errorf("failed to read code file %s: %w", codeFile, err)
	}
	codeLines := strings.Split(string(codeBytes), "\n")

	// Simulate some basic static analysis or AI-derived suggestions
	generated := []CodeSuggestion{}
	for i, line := range codeLines {
		lineNumber := i + 1
		if strings.Contains(line, "TODO:") {
			generated = append(generated, CodeSuggestion{
				LineNumber:  lineNumber,
				Type:        "improvement",
				Description: "Found a TODO comment. Consider addressing this before merging.",
			})
		}
		if strings.Contains(line, "fmt.Println") {
			generated = append(generated, CodeSuggestion{
				LineNumber:  lineNumber,
				Type:        "style",
				Description: "Using fmt.Println for debugging. Ensure this is removed in production code.",
				SuggestedFix: "// log.Printf(\"Debug info: %v\", varName)",
			})
		}
		if strings.Contains(line, "err != nil") && !strings.Contains(line, "return") {
			generated = append(generated, CodeSuggestion{
				LineNumber:  lineNumber,
				Type:        "bug",
				Description: "Error check without a return. Potential unhandled error path.",
				SuggestedFix: "if err != nil { return err }",
			})
		}
	}

	outputBytes, err := json.MarshalIndent(generated, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal suggestions: %w", err)
	}

	fmt.Printf("--- Generated Suggestions for %s (simulated) ---\n", codeFile)
	fmt.Println(string(outputBytes))
	fmt.Println("------------------------------------------------")
	fmt.Println("These suggestions demonstrate the expected JSON format for AI-generated reviews.")
	return nil
}

// ANSI escape codes for coloring terminal output
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorMagenta = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
	colorGray   = "\033[90m" // Brighter black / dark gray
)

func init() {
	// Enable virtual terminal processing for Windows if not already enabled
	// This helps ensure ANSI colors work on Windows terminals.
	if os.Getenv("TERM") == "" && strings.Contains(strings.ToLower(os.Getenv("OS")), "windows") {
		// This is a simplified check; a more robust solution would use syscalls
		// to enable VT processing specifically. For a prototype, this is often sufficient
		// if the terminal supports it (e.g., VS Code terminal, modern cmd/PowerShell).
		// No-op for now, as modern terminals often handle this.
	}
}
