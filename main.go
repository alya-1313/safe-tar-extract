package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type summary struct {
	Archive     string `json:"archive"`
	Destination string `json:"destination"`
	Files       int    `json:"files"`
	Bytes       int64  `json:"bytes"`
}

func main() {
	archive, dir, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "usage: safeextract <archive.tar> --dir <out>")
		os.Exit(2)
	}

	result, err := Extract(archive, dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "safeextract: %v\n", err)
		os.Exit(1)
	}

	out := summary{Archive: archive, Destination: dir, Files: result.Files, Bytes: result.Bytes}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintf(os.Stderr, "safeextract: %v\n", err)
		os.Exit(1)
	}
}

func parseArgs(args []string) (string, string, error) {
	var archive, dir string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--dir":
			if i+1 >= len(args) {
				return "", "", fmt.Errorf("--dir needs a value")
			}
			dir = args[i+1]
			i++
		case strings.HasPrefix(arg, "--dir="):
			dir = strings.TrimPrefix(arg, "--dir=")
		case strings.HasPrefix(arg, "-"):
			return "", "", fmt.Errorf("unknown flag %q", arg)
		case archive == "":
			archive = arg
		default:
			return "", "", fmt.Errorf("unexpected argument %q", arg)
		}
	}
	if archive == "" || dir == "" {
		return "", "", fmt.Errorf("archive and --dir are required")
	}
	return archive, dir, nil
}
