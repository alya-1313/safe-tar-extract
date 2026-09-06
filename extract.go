package main

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const backslashRune = 92

type ExtractResult struct {
	Files int
	Bytes int64
}

func Extract(archivePath, destDir string) (ExtractResult, error) {
	var result ExtractResult
	if archivePath == "" || destDir == "" {
		return result, fmt.Errorf("archive and destination are required")
	}

	root, err := filepath.Abs(destDir)
	if err != nil {
		return result, err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return result, err
	}

	f, err := os.Open(archivePath)
	if err != nil {
		return result, err
	}
	defer f.Close()

	tr := tar.NewReader(f)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return result, err
		}

		rel, err := safeRelPath(hdr.Name)
		if err != nil {
			return result, err
		}
		target := filepath.Join(root, filepath.FromSlash(rel))
		if err := ensureWithin(root, target); err != nil {
			return result, err
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return result, err
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return result, err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return result, err
			}
			n, copyErr := io.Copy(out, tr)
			closeErr := out.Close()
			if copyErr != nil {
				return result, copyErr
			}
			if closeErr != nil {
				return result, closeErr
			}
			result.Files++
			result.Bytes += n
		default:
			return result, fmt.Errorf("unsupported entry %q type %q", hdr.Name, hdr.Typeflag)
		}
	}
	return result, nil
}

func safeRelPath(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("empty entry name")
	}
	if strings.ContainsRune(name, backslashRune) {
		return "", fmt.Errorf("entry %q contains a backslash", name)
	}
	if path.IsAbs(name) || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("entry %q is absolute", name)
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return "", fmt.Errorf("entry %q contains a parent segment", name)
		}
	}
	cleaned := path.Clean(name)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("entry %q escapes the destination", name)
	}
	return cleaned, nil
}

func ensureWithin(root, target string) error {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("entry target %q escapes destination", target)
	}
	return nil
}
