package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const usage = `ezrank ranks items from the command line.

Usage:
  ezrank -i <input-file> [-ri <ranked-input-file>] -o <output-file>
  ezrank [--help]

Options:
  -i          Input text file (required).
  -ri         Already ranked text file, highest item first (optional).
  -o          Output text file (required).
  -h, --help  Show this help.
`

func main() {
	args := os.Args[1:]
	flags := flag.NewFlagSet("ezrank", flag.ExitOnError)
	flags.Usage = func() { fmt.Fprint(flags.Output(), usage) }
	inputPath := flags.String("i", "", "Input text file (required).")
	rankedInputPath := flags.String("ri", "", "Already ranked text file, highest item first (optional).")
	outputPath := flags.String("o", "", "Output text file (required).")
	var help bool
	flags.BoolVar(&help, "h", false, "Show this help.")
	flags.BoolVar(&help, "help", false, "Show this help.")
	flags.Parse(args)

	if len(args) == 0 || help {
		fmt.Print(usage)
		return
	}

	if flags.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "ezrank: unexpected positional arguments %q\nRun ezrank --help for usage.\n", flags.Args())
		os.Exit(2)
	}
	if *inputPath == "" || *outputPath == "" {
		fmt.Fprintln(os.Stderr, "ezrank: -i and -o are required.\nRun ezrank --help for usage.")
		os.Exit(2)
	}

	if err := run(*inputPath, *rankedInputPath, *outputPath); err != nil {
		fmt.Fprintf(os.Stderr, "ezrank: %v\n", err)
		os.Exit(1)
	}
}

func run(inputPath, rankedInputPath, outputPath string) error {
	items, lineEnding, err := readItems(inputPath)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	var ranked []string
	if rankedInputPath != "" {
		var rankedLineEnding string
		ranked, rankedLineEnding, err = readItems(rankedInputPath)
		if err != nil {
			return fmt.Errorf("read ranked input: %w", err)
		}
		if lineEnding == "" {
			lineEnding = rankedLineEnding
		}

		alreadyRanked := make(map[string]bool, len(ranked))
		for _, item := range ranked {
			alreadyRanked[item] = true
		}
		items = slices.DeleteFunc(items, func(item string) bool {
			return alreadyRanked[item]
		})
	}
	if lineEnding == "" {
		lineEnding = "\n"
	}
	rand.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})

	ranked, err = rankItems(items, ranked, bufio.NewReader(os.Stdin), os.Stdout)
	if err != nil {
		return err
	}
	if err := writeRanking(outputPath, ranked, lineEnding); err != nil {
		return fmt.Errorf("write output %q: %w", outputPath, err)
	}
	return nil
}

func readItems(path string) ([]string, string, error) {
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return nil, "", err
	}

	input := string(data)
	lineEnding := ""
	if firstNewline := strings.IndexByte(input, '\n'); firstNewline >= 0 {
		lineEnding = "\n"
		if firstNewline > 0 && input[firstNewline-1] == '\r' {
			lineEnding = "\r\n"
		}
	}
	input = strings.ReplaceAll(input, "\r\n", "\n")
	return strings.Split(strings.TrimSuffix(input, "\n"), "\n"), lineEnding, nil
}

func rankItems(items, ranked []string, responses *bufio.Reader, prompts io.Writer) ([]string, error) {
	ranked = slices.Grow(ranked, len(items))
	for _, item := range items {
		// Search the half-open range [low, high) for the insertion position.
		low, high := 0, len(ranked)
		for low < high {
			middle := low + (high-low)/2
			higher, err := promptComparison(responses, prompts, item, ranked[middle], middle+1)
			if err != nil {
				return nil, err
			}
			if higher {
				high = middle
			} else {
				low = middle + 1
			}
		}
		ranked = slices.Insert(ranked, low, item)
	}
	return ranked, nil
}

func promptComparison(responses *bufio.Reader, prompts io.Writer, item, rankedItem string, rank int) (bool, error) {
	for {
		if _, err := fmt.Fprintf(prompts, "Rank %q relative to %q (ranked %d).\nEnter 1 for higher or 2 for lower:\n", item, rankedItem, rank); err != nil {
			return false, fmt.Errorf("show comparison: %w", err)
		}
		response, err := responses.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return false, fmt.Errorf("read comparison: %w", err)
		}
		switch strings.TrimSpace(response) {
		case "1":
			return true, nil
		case "2":
			return false, nil
		}
		if errors.Is(err, io.EOF) {
			return false, errors.New("input ended before ranking was complete")
		}
		if _, err := fmt.Fprintln(prompts, "Please enter 1 or 2."); err != nil {
			return false, fmt.Errorf("show comparison: %w", err)
		}
	}
}

func writeRanking(path string, ranked []string, lineEnding string) error {
	if lineEnding == "\n" && slices.ContainsFunc(ranked, func(item string) bool {
		return strings.HasSuffix(item, "\r")
	}) {
		// Keep an item's trailing carriage return distinct from the delimiter.
		lineEnding = "\r\n"
	}

	destination, err := os.Lstat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	file, err := os.CreateTemp(filepath.Dir(path), ".ezrank-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	var writeErr error
	if len(ranked) > 0 {
		_, writeErr = file.WriteString(strings.Join(ranked, lineEnding) + lineEnding)
	}
	if writeErr == nil && destination != nil && destination.Mode().IsRegular() {
		writeErr = file.Chmod(destination.Mode().Perm())
	}
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
