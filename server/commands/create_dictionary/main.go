package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/SoWieMarkus/schmubble/core/game/dictionary"
)

const (
	wordsExtension = ".words"
	dictExtension  = ".dict"
	outputDir      = "../../core/dictionary/dictionaries"
)

// Convert a list of words into a trie and save it to a file
func main() {
	fmt.Println("📚 Dictionary Creator Started!")

	// Set the input directory to ../../assets/words
	inputDir := "../../assets/words"

	fmt.Printf("🔍 Scanning directory: %s\n", inputDir)

	// Find all .words files
	wordsFiles, err := findWordsFiles(inputDir)
	if err != nil {
		fmt.Printf("❌ Error finding .words files: %v\n", err)
		os.Exit(1)
	}

	if len(wordsFiles) == 0 {
		fmt.Println("⚠️  No .words files found in the current directory")
		return
	}

	fmt.Printf("✨ Found %d .words files:\n", len(wordsFiles))
	for _, file := range wordsFiles {
		fmt.Printf("   📄 %s\n", file)
	}

	// Ensure output directory exists
	if err := ensureOutputDir(); err != nil {
		fmt.Printf("❌ Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	// Process each .words file
	for _, wordsFile := range wordsFiles {
		fmt.Printf("\n🔄 Processing %s...\n", wordsFile)

		if err := processWordsFile(wordsFile); err != nil {
			fmt.Printf("❌ Error processing %s: %v\n", wordsFile, err)
			continue
		}

		fmt.Printf("✅ Successfully created dictionary for %s\n", wordsFile)
	}

	fmt.Println("\n🎉 Dictionary creation completed!")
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

// ensureOutputDir creates the output directory if it doesn't exist
func ensureOutputDir() error {
	return os.MkdirAll(outputDir, 0755)
}

// processWordsFile reads a .words file, creates a trie, and saves it as .dict
func processWordsFile(wordsFilePath string) error {
	// Read words from file
	fmt.Println("   📖 Reading words from file...")
	words, err := readWordsFromFile(wordsFilePath)
	if err != nil {
		return fmt.Errorf("failed to read words: %w", err)
	}

	fmt.Printf("   📊 Found %d words\n", len(words))

	// Create trie from words
	fmt.Println("   🌳 Building trie...")
	trie := dictionary.NewTrie()
	for _, word := range words {
		err := trie.Insert(strings.ToUpper(strings.TrimSpace(word)))
		if err != nil {
			return fmt.Errorf("failed to insert word %q: %w", word, err)
		}
	}

	// Export trie to dictionary format
	fmt.Println("   🔧 Exporting trie...")
	dictContent := trie.Export()

	// Test the dictionary by importing it and checking all words
	fmt.Println("   🧪 Testing dictionary...")
	if err := testDictionary(dictContent, words); err != nil {
		return fmt.Errorf("dictionary test failed: %w", err)
	}

	// Generate output file path
	baseName := strings.TrimSuffix(filepath.Base(wordsFilePath), wordsExtension)
	outputPath := filepath.Join(outputDir, baseName+dictExtension)

	// Save to file
	fmt.Printf("   💾 Saving to %s...\n", outputPath)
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
		fmt.Printf("   ❌ First %d missing words: %v\n", exampleCount, missingWords[:exampleCount])
		return fmt.Errorf("missing words in dictionary: %d of %d missing", len(missingWords), len(originalWords))
	}

	fmt.Printf("   ✅ Dictionary test passed - all %d words found\n", len(originalWords))
	return nil
}
