package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {

	// process command line arguments
	if len(os.Args) != 4 {
		fmt.Fprintf(os.Stderr, "Error: Invalid argument count\n")
		fmt.Fprintf(os.Stderr, "Usage: %s <fileaname> <string_to_replace> <replacement_string>\n", os.Args[0])
		os.Exit(1)
	}

	filename := os.Args[1]
	target := os.Args[2]
	replacement := os.Args[3]
	fmt.Printf("Starting string replacement: [%s] %s → %s\n", filename, target, replacement)

	// read the file into memory
	inputData, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file %s: %v\n", filename, err)
		os.Exit(1)
	}

	inputReader := bytes.NewReader(inputData)
	var outputBuffer bytes.Buffer

	// perform text replacement
	found, err := ReplaceLine(inputReader, &outputBuffer, target, replacement)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error processing text replacement: %v\n", err)
		os.Exit(1)
	}

	if !found {
		fmt.Println("No matches found. No file updates are necessary")
		return
	}

	// save changes to the file
	err = os.WriteFile(filename, outputBuffer.Bytes(), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error saving file: %v\n", err)
	}

	fmt.Println("Text replacement succeeded!")
}
