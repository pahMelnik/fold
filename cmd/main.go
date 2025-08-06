package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

func main() {
	var (
		bFlag, sFlag bool
		wFlag        int
		fileName     string
		scanner      *bufio.Scanner
	)
	flag.BoolVar(&bFlag, "b", false, "Count width in bytes rather than column positions.")
	flag.BoolVar(&sFlag, "s", false, "Fold line after the last blank character within the first width column positions (or bytes).")
	flag.IntVar(&wFlag, "w", 80, "width\nSpecify a line width to use instead of the default 80 columns.  The width value should be a multiple of 8 if tabs are present, or the tabs should be expanded\nusing expand(1) before using fold.")
	flag.Parse()

	fmt.Println(flag.Args())
	if len(flag.Args()) > 0 {
		fileName = flag.Args()[0]
		file, err := os.Open(fileName)
		if err != nil {
			fmt.Fprintln(os.Stderr, fileName, ": No such file or directory")
			os.Exit(1)
		}
		defer file.Close()
		scanner = bufio.NewScanner(file)
	} else {
		scanner = bufio.NewScanner(os.Stdin)
	}
	for scanner.Scan() {
		line := scanner.Text()
		for len(line) > 0 {
			stop := min(wFlag, len(line))
			fmt.Fprintln(os.Stdout, line[:stop])
			line = line[stop:]
		}
	}
}
