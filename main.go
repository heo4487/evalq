package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// readCases streams case names from an ini-style file.
func readCases(path string, limit int) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cases []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if idx := strings.IndexByte(line, '#'); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" || strings.HasPrefix(line, "[") {
			continue
		}
		if idx := strings.IndexByte(line, '='); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" {
			continue
		}
		cases = append(cases, line)
		if limit > 0 && len(cases) >= limit {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return cases, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: evalq <cases.ini>")
		os.Exit(2)
	}
	cases, err := readCases(os.Args[1], 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot read cases: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("read %d cases\n", len(cases))
}
