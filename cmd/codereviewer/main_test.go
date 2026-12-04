package main

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestCodeSuggestionParsing(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "codereviewer-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	suggestions := []CodeSuggestion{
		{
			LineNumber:   1,
			Type:         "bug",
			Description:  "Test bug description",
			SuggestedFix: "fix code here",
		},
	}

	suggestionsBytes, err := json.Marshal(suggestions)
	if err != nil {
		t.Fatalf("failed to marshal suggestions: %v", err)
	}

	suggestionsFile := filepath.Join(tmpDir, "suggestions.json")
	err = ioutil.WriteFile(suggestionsFile, suggestionsBytes, 0644)
	if err != nil {
		t.Fatalf("failed to write suggestions file: %v", err)
	}

	codeFile := filepath.Join(tmpDir, "code.go")
	err = ioutil.WriteFile(codeFile, []byte("package main\n"), 0644)
	if err != nil {
		t.Fatalf("failed to write code file: %v", err)
	}

	err = reviewCode(codeFile, suggestionsFile)
	if err != nil {
		t.Errorf("expected reviewCode to succeed, got error: %v", err)
	}
}

func TestGenerateSuggestionsPlaceholder(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "codereviewer-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	codeContent := []byte("package main\n\n// TODO: fix this\nfunc main() {\n\tfmt.Println(\"debug\")\n}\n")
	codeFile := filepath.Join(tmpDir, "code.go")
	err = ioutil.WriteFile(codeFile, codeContent, 0644)
	if err != nil {
		t.Fatalf("failed to write code file: %v", err)
	}

	err = generateSuggestionsPlaceholder(codeFile)
	if err != nil {
		t.Errorf("expected generateSuggestionsPlaceholder to succeed, got error: %v", err)
	}
}
