package main

import (
	"bufio"
	"strings"
)

type Entry struct {
	Depth   int
	Name    string
	IsDir   bool
	Comment string
}

func extractTree(scanner *bufio.Scanner) []string {
	var lines []string
	inFense := false
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFense = !inFense
			continue
		}
		if inFense {
			lines = append(lines, line)
			continue
		}
		if isTreeOutput(line) {
			lines = append(lines, line)
		}

	}
	return lines
}

func isTreeOutput(line string) bool {
	if strings.TrimSpace(line) == "" {
		return false
	}
	prefix := line
	if len(prefix) > 4 {
		prefix = prefix[:4]
	}
	if strings.ContainsAny(prefix, "│├└") {
		return true
	}
	if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
		fields := strings.Fields(line)
		if len(fields) > 0 && !strings.HasPrefix(fields[0], "#") {
			return true
		}
	}
	return false
}

func parseLine(line string) (depth int, name string, isDir bool, comment string, ok bool) {
	if idx := strings.Index(line, " #"); idx != -1 {
		comment = strings.TrimSpace(line[idx+2:])
		line = line[:idx]
	}
	line = strings.TrimRight(line, " \t")
	if strings.TrimSpace(line) == "" {
		return
	}

	runes := []rune(line)
	branchIdx := -1
	for i, r := range runes {
		if r == '├' || r == '└' {
			branchIdx = i
			break
		}
	}

	if branchIdx < 0 {
		name = strings.TrimSpace(line)
		isDir = strings.HasSuffix(name, "/")
		name = strings.TrimSuffix(name, "/")
		ok = name != ""
		return
	}

	depth = branchIdx/4 + 1

	rest := string(runes[branchIdx+1:])
	rest = strings.TrimLeft(rest, "─ ")
	name = strings.TrimSpace(rest)
	isDir = strings.HasSuffix(name, "/")
	name = strings.TrimSuffix(name, "/")
	ok = name != ""
	return
}

func parseTree(lines []string) []Entry {
	var entries []Entry
	for _, line := range lines {
		depth, name, isDir, comment, ok := parseLine(line)
		if !ok || name == "" {
			continue
		}
		entries = append(entries, Entry{
			Depth:   depth,
			Name:    name,
			IsDir:   isDir,
			Comment: comment,
		})
	}
	return entries
}
