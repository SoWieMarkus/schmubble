package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/content"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

const (
	wordsExtension = ".words"
	dictExtension  = ".dawg"
)

// Convert each list of words into a minimal DAWG and save it as a binary file
func main() {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		slog.Error("Failed to get current file path")
		os.Exit(1)
	}

	currentDirectory := filepath.Dir(currentFile)
	inputDirectory := filepath.Join(currentDirectory, "..", "..", "assets", "words")
	outputDirectory := filepath.Join(currentDirectory, "..", "..", "assets", "languages", "dictionaries")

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

// processWordsFile reads a .words file, builds a DAWG, and saves it as .dawg
func processWordsFile(wordsFilePath string, outputDirectory string) error {
	// Read words from file
	slog.Info("Reading words from .words file", "file", wordsFilePath)
	words, err := readWordsFromFile(wordsFilePath)
	if err != nil {
		return fmt.Errorf("failed to read words: %w", err)
	}

	slog.Info("Found words", "count", len(words))

	// Build the DAWG from the words
	slog.Info("Building DAWG...")
	builder := language.NewBuilder()
	for _, word := range words {
		if err := builder.Insert(normalizeWord(word)); err != nil {
			return fmt.Errorf("failed to insert word %q: %w", word, err)
		}
	}
	dawg := builder.Build()
	slog.Info("Built DAWG", "nodes", dawg.NodeCount(), "edges", dawg.EdgeCount())

	// Encode the DAWG to its binary format
	slog.Info("Encoding DAWG...")
	dictContent, err := dawg.MarshalBinary()
	if err != nil {
		return fmt.Errorf("failed to encode DAWG: %w", err)
	}

	// Test the dictionary by decoding it and checking all words
	slog.Info("Testing dictionary...")
	if err := testDictionary(dictContent, words); err != nil {
		return fmt.Errorf("dictionary test failed: %w", err)
	}

	// Generate output file path
	baseName := strings.TrimSuffix(filepath.Base(wordsFilePath), wordsExtension)
	outputPath := filepath.Join(outputDirectory, baseName+dictExtension)

	// Keep the dictionary that is replaced, moves played with it stay valid
	if err := archiveReplaced(outputPath, baseName, dictContent); err != nil {
		return fmt.Errorf("failed to archive the replaced dictionary: %w", err)
	}

	// Save to file
	slog.Info("Saving to .dawg file", "file", outputPath, "bytes", len(dictContent), "id", content.ID(dictContent))
	if err := os.WriteFile(outputPath, dictContent, 0644); err != nil {
		return fmt.Errorf("failed to save dictionary: %w", err)
	}

	return nil
}

// archiveReplaced copies the dictionary at path into the archive when the new
// content differs from it, and lists it in the archive index with today as
// the day it was superseded.
func archiveReplaced(path, code string, newContent []byte) error {
	old, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	oldID := content.ID(old)
	if oldID == content.ID(newContent) {
		slog.Info("Dictionary unchanged", "language", code, "id", oldID)
		return nil
	}

	archiveDirectory := filepath.Join(filepath.Dir(path), "archive")
	indexPath := filepath.Join(archiveDirectory, languages.ArchiveIndex)
	index := []languages.ArchivedDictionary{}
	raw, err := os.ReadFile(indexPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err == nil {
		if err := json.Unmarshal(raw, &index); err != nil {
			return fmt.Errorf("read %s: %w", indexPath, err)
		}
	}

	entry := languages.ArchivedDictionary{
		Language:     language.Code(code),
		ID:           oldID,
		SupersededAt: time.Now().UTC().Truncate(24 * time.Hour),
	}
	if slices.ContainsFunc(index, func(a languages.ArchivedDictionary) bool { return a.Language == entry.Language && a.ID == entry.ID }) {
		return nil
	}
	if err := os.MkdirAll(archiveDirectory, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(archiveDirectory, entry.File()), old, 0644); err != nil {
		return err
	}
	index = append(index, entry)
	raw, err = json.MarshalIndent(index, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(indexPath, append(raw, '\n'), 0644); err != nil {
		return err
	}
	slog.Info("Archived the replaced dictionary", "language", code, "id", oldID)
	slog.Warn("The dictionary changed: rerate the levels with `go run ./tools/level_generator -rerate -language " + code + "`")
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

// normalizeWord brings a word into the form stored in the dictionary
func normalizeWord(word string) string {
	return strings.ToUpper(strings.TrimSpace(word))
}

// testDictionary decodes a dictionary and verifies it contains exactly the original words
func testDictionary(dict []byte, originalWords []string) error {
	dawg, err := language.Load(dict)
	if err != nil {
		return fmt.Errorf("failed to load dictionary: %w", err)
	}

	// Check each original word
	expected := map[string]bool{}
	missingWords := []string{}
	for _, word := range originalWords {
		normalized := normalizeWord(word)
		expected[normalized] = true
		if !dawg.HasWord(normalized) {
			missingWords = append(missingWords, normalized)
		}
	}

	if len(missingWords) > 0 {
		exampleCount := min(10, len(missingWords))
		slog.Info("First missing words", "count", exampleCount, "words", missingWords[:exampleCount])
		return fmt.Errorf("missing words in dictionary: %d of %d missing", len(missingWords), len(originalWords))
	}

	// Check that the dictionary contains no additional words
	count := 0
	for word := range dawg.Words() {
		if !expected[word] {
			return fmt.Errorf("unexpected word %q in dictionary", word)
		}
		count++
	}
	if count != len(expected) {
		return fmt.Errorf("dictionary has %d words, expected %d", count, len(expected))
	}

	slog.Info("Dictionary test passed - exactly the input words found", "count", count)
	return nil
}
