package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Stats struct {
	Dirs  int
	Files int
}

func createStructure(root string, entries []Entry, dryRun, verbose bool) (Stats, error) {
	var stats Stats

	if len(entries) == 0 {
		return stats, fmt.Errorf("no entries found — is the markdown formatted correctly?")
	}

	rootEntry := entries[0]
	rootPath := filepath.Join(root, rootEntry.Name)

	if err := mkdir(rootPath, dryRun); err != nil {
		return stats, err
	}
	logEntry("DIR ", rootPath, rootEntry.Comment, dryRun, verbose)
	stats.Dirs++

	type frame struct {
		path  string
		depth int
	}
	stack := []frame{{path: rootPath, depth: rootEntry.Depth}}

	for _, entry := range entries[1:] {
		for len(stack) > 0 && stack[len(stack)-1].depth >= entry.Depth {
			stack = stack[:len(stack)-1]
		}

		var parentPath string
		if len(stack) == 0 {
			parentPath = root
		} else {
			parentPath = stack[len(stack)-1].path
		}

		fullPath := filepath.Join(parentPath, entry.Name)

		if entry.IsDir {
			if err := mkdir(fullPath, dryRun); err != nil {
				return stats, err
			}
			logEntry("DIR ", fullPath, entry.Comment, dryRun, verbose)
			stats.Dirs++
			stack = append(stack, frame{path: fullPath, depth: entry.Depth})
		} else {
			if err := touch(fullPath, dryRun); err != nil {
				return stats, err
			}
			logEntry("FILE", fullPath, entry.Comment, dryRun, verbose)
			stats.Files++
		}
	}

	return stats, nil
}

func mkdir(path string, dryRun bool) error {
	if dryRun {
		return nil
	}
	return os.MkdirAll(path, 0o755)
}

func touch(path string, dryRun bool) error {
	if dryRun {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return nil
		}
		return err
	}
	return f.Close()
}

func logEntry(kind, path, comment string, dryRun, verbose bool) {
	if !verbose && !dryRun {
		return
	}

	tag := "  "
	if dryRun {
		tag = "~"
	}

	line := fmt.Sprintf("%s %s  %s", tag, kind, path)
	if verbose && comment != "" {
		line += "  " + dim("# "+comment)
	}
	fmt.Println(line)
}

func dim(s string) string {
	if !isTerminal() {
		return s
	}
	return "\033[2m" + s + "\033[0m"
}

func isTerminal() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func printSummary(root string, entries []Entry, stats Stats, dryRun bool) {
	verb := "Created"
	if dryRun {
		verb = "Would create"
	}
	fmt.Printf("\n%s %d dirs and %d files under %s\n",
		verb, stats.Dirs, stats.Files, root)

	if len(entries) > 0 {
		fmt.Printf("  %s/\n", entries[0].Name)
	}

	if len(entries) > 8 {
		shown := entries[1:4]
		for _, e := range shown {
			indent := strings.Repeat("  ", e.Depth)
			marker := "├──"
			suffix := ""
			if e.IsDir {
				suffix = "/"
			}
			fmt.Printf("  %s%s %s%s\n", indent, marker, e.Name, suffix)
		}
		fmt.Printf("  ... (%d more)\n", len(entries)-4)
	}
}
