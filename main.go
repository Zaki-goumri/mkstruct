package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

const usage = `mkstruct — scaffold a project from a Markdown directory tree
 
Usage:
  mkstruct [flags] <schema.md>
  cat schema.md | mkstruct [flags]
 
Flags:
  -root string    output root directory (default ".")
  -dry-run        print actions without touching the filesystem
  -v              verbose: show every file/dir as it is created
 
Examples:
  mkstruct schema.md
  mkstruct -root ./projects/goedge -v schema.md
  mkstruct -dry-run schema.md
  cat README.md | mkstruct -root /tmp/preview
`

func main() {
	var (
		root    = flag.String("root", ".", "output root dir")
		dryRun  = flag.Bool("dry-run", false, "print actions without creating files")
		verbose = flag.Bool("v", false, "verbose output")
	)
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	flag.Parse()
	var scanner *bufio.Scanner

	args := flag.Args()
	switch len(args) {
	case 0:
		info, err := os.Stdin.Stat()
		if err != nil || (info.Mode()&os.ModeCharDevice) != 0 {
			fmt.Fprint(os.Stderr, usage)
			os.Exit(1)
		}
	case 1:
		f, err := os.Open(args[0])
		if err != nil {
			fatalf("cannot open %q: %v", args[0], err)
		}
		defer f.Close()
		scanner = bufio.NewScanner(f)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	rawLines := extractTree(scanner)
	if len(rawLines) == 0 {
		fatalf("tree was found but produced no entries — check for unusual characters")
	}

	entries := parseTree(rawLines)
	if len(entries) == 0 {
		fatalf("parseTree returned no entries")
	}

	if *dryRun {
		fmt.Println("[dry-run] no files will be created")
		fmt.Println()
	}

	stats, err := createStructure(*root, entries, *dryRun, *verbose)
	if err != nil {
		fatalf("scaffold failed: %v", err)
	}

	printSummary(*root, entries, stats, *dryRun)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "mkstruct: "+format+"\n", args...)
	os.Exit(1)
}
