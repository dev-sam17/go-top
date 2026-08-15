package collector

import (
	"os"
	"strings"
)

// readFileContent reads an entire file and returns its trimmed content.
func readFileContent(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// splitLines splits text into lines.
func splitLines(s string) []string {
	return strings.Split(s, "\n")
}

// splitFields splits a line into whitespace-separated fields.
func splitFields(s string) []string {
	return strings.Fields(s)
}
