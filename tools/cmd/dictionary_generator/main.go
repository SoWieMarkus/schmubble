package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
)

const (
	wordsExtension = ".words"
	dictExtension  = ".dict"
)

// Convert a list of words into a trie and save it to a file
func main() {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		slog.Error("Failed to get current file path")
		os.Exit(1)
	}

	currentDirectory := filepath.Dir(currentFile)
	inputDirectory := filepath.Join(currentDirectory, "..", "..", "..", "words")
	outputDirectory := filepath.Join(currentDirectory, "..", "..", "..", "core", "dictionary", "dictionaries")

	slog.Info("Started generating dictionaries", "input", inputDirectory, "output", outputDirectory)
	slog.Info("Scanning input directory for .words files")

	// Find all .words files
	wordsFiles, err := findWordsFiles(inputDirectory)
	if err != nil {
		slog.Error("Failed to find .words files", "error", err)
		os.Exit(1)
	}

	if len(wordsFiles) == 0 {
		slog.Warn("No .words files found in the current directory")
		return
	}

	slog.Info("Found .words files", "count", len(wordsFiles))

	// Ensure output directory exists
	if err := os.MkdirAll(outputDirectory, 0755); err != nil {
		slog.Error("Failed to create output directory", "error", err)
		os.Exit(1)
	}

	for _, wordsFile := range wordsFiles {
		slog.Info("Processing .words file", "file", wordsFile)
		if err := processWordsFile(wordsFile, outputDirectory); err != nil {
			slog.Error("Failed to process .words file", "file", wordsFile, "error", err)
			continue
		}
		slog.Info("Successfully created dictionary for .words file", "file", wordsFile)
	}
	slog.Info("Dictionary creation completed!")
}

// findWordsFiles recursively finds all .words files in the given directory
func findWordsFiles(rootDir string) ([]string, error) {
	var wordsFiles []string

	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && strings.HasSuffix(path, wordsExtension) {
			wordsFiles = append(wordsFiles, path)
		}

		return nil
	})

	return wordsFiles, err
}

// processWordsFile reads a .words file, creates a trie, and saves it as .dict
func processWordsFile(wordsFilePath string, outputDirectory string) error {
	// Read words from file
	slog.Info("Reading words from .words file", "file", wordsFilePath)
	words, err := readWordsFromFile(wordsFilePath)
	if err != nil {
		return fmt.Errorf("failed to read words: %w", err)
	}

	slog.Info("Found words", "count", len(words))

	// Create trie from words
	slog.Info("Building trie...")
	trie := dictionary.NewTrie()
	for _, word := range words {
		err := trie.Insert(strings.ToUpper(strings.TrimSpace(word)))
		if err != nil {
			return fmt.Errorf("failed to insert word %q: %w", word, err)
		}
	}

	// Export trie to dictionary format
	slog.Info("Exporting trie...")
	dictContent := trie.Export()

	// Test the dictionary by importing it and checking all words
	slog.Info("Testing dictionary...")
	if err := testDictionary(dictContent, words); err != nil {
		return fmt.Errorf("dictionary test failed: %w", err)
	}

	// Generate output file path
	baseName := strings.TrimSuffix(filepath.Base(wordsFilePath), wordsExtension)
	outputPath := filepath.Join(outputDirectory, baseName+dictExtension)

	// Save to file
	slog.Info("Saving to .dict file", "file", outputPath)
	if err := saveDictToFile(outputPath, dictContent); err != nil {
		return fmt.Errorf("failed to save dictionary: %w", err)
	}

	return nil
}

// readWordsFromFile reads all words from a file, one word per line
func readWordsFromFile(filePath string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}

	var words []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		word := strings.TrimSpace(scanner.Text())
		if word != "" { // Skip empty lines
			words = append(words, word)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("failed to close file: %w", err)
	}

	return words, nil
}

// saveDictToFile saves the dictionary content to a file
func saveDictToFile(filePath, content string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	if _, err = file.WriteString(content); err != nil {
		return fmt.Errorf("failed to write dictionary content: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("failed to close file: %w", err)
	}
	return nil
}

// testDictionary imports a dictionary file and verifies all original words are present
func testDictionary(dict string, originalWords []string) error {
	// Import the dictionary
	testTrie, err := dictionary.Import(dict)
	if err != nil {
		return fmt.Errorf("failed to import dictionary: %w", err)
	}

	// Check each original word
	missingWords := []string{}
	for _, word := range originalWords {
		upperWord := strings.ToUpper(strings.TrimSpace(word))
		if !testTrie.HasWord(upperWord) {
			missingWords = append(missingWords, upperWord)
		}
	}

	if len(missingWords) > 0 {
		exampleCount := min(10, len(missingWords))
		slog.Info("First missing words", "count", exampleCount, "words", missingWords[:exampleCount])
		return fmt.Errorf("missing words in dictionary: %d of %d missing", len(missingWords), len(originalWords))
	}

	slog.Info("Dictionary test passed - all words found", "count", len(originalWords))
	return nil
}
