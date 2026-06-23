package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

// ReplaceLine reads text lines from 'r' and writes it to 'w', replacing occurrences of 'target' with 'replacement'
func ReplaceLine(r io.Reader, w io.Writer, target string, replacement string) (bool, error) {
	if target == "" {
		return false, fmt.Errorf("target search string cannot be empty")
	}

	// detect the line ending using Peek()
	reader := bufio.NewReader(r)
	// use Unix style line ending as default
	lineEnding := []byte("\n")
	if peekBytes, _ := reader.Peek(4096); bytes.Contains(peekBytes, []byte("\r\n")) {
		lineEnding = []byte("\r\n")
	}

	scanner := bufio.NewScanner(reader)
	writer := bufio.NewWriter(w)

	// Convert string to bytes, since bitwise comparison will be executed
	targetBytes := []byte(target)
	replacementBytes := []byte(replacement)

	found := false
	for scanner.Scan() {
		line := scanner.Bytes() // returns the actual buffer without allocation
		if bytes.Equal(line, targetBytes) {
			line = replacementBytes
			found = true
		}
		if _, err := writer.Write(line); err != nil {
			return false, fmt.Errorf("failed to write line: %w", err)
		}
		if _, err := writer.Write(lineEnding); err != nil {
			return false, fmt.Errorf("failed to write newline: %w", err)
		}
	}

	if err := scanner.Err(); err != nil {
		return false, fmt.Errorf("error scanning stream: %w", err)
	}

	// write the updated buffer to the file
	if err := writer.Flush(); err != nil {
		return false, fmt.Errorf("failed to flush writer: %w", err)
	}
	return found, nil
}
