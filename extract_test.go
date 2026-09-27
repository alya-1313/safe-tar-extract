package main

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSafeRelPath(t *testing.T) {
	cases := []struct {
		name string
		want string
		ok   bool
	}{
		{"dir/file.txt", "dir/file.txt", true},
		{"./dir/file.txt", "dir/file.txt", true},
		{"../escape.txt", "", false},
		{"/abs.txt", "", false},
		{"a/../../b", "", false},
		{"a/../b", "", false},
		{"a" + string(rune(92)) + "b", "", false},
		{"", "", false},
	}
	for _, tc := range cases {
		got, err := safeRelPath(tc.name)
		if tc.ok && err != nil {
			t.Fatalf("safeRelPath(%q) error: %v", tc.name, err)
		}
		if !tc.ok && err == nil {
			t.Fatalf("safeRelPath(%q) accepted unsafe name", tc.name)
		}
		if tc.ok && got != tc.want {
			t.Fatalf("safeRelPath(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

type tarEntry struct {
	name string
	body string
	dir  bool
}

func writeTar(t *testing.T, entries []tarEntry) string {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, entry := range entries {
		hdr := &tar.Header{
			Name:     entry.name,
			Mode:     0o644,
			Size:     int64(len(entry.body)),
			Typeflag: tar.TypeReg,
		}
		if entry.dir {
			hdr.Typeflag = tar.TypeDir
			hdr.Mode = 0o755
			hdr.Size = 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if !entry.dir {
			if _, err := tw.Write([]byte(entry.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "bundle.tar")
	if err := os.WriteFile(archive, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return archive
}

func TestExtractWritesRegularFiles(t *testing.T) {
	archive := writeTar(t, []tarEntry{
		{name: "dir/", dir: true},
		{name: "dir/hello.txt", body: "hello\n"},
	})
	dest := t.TempDir()
	result, err := Extract(archive, dest)
	if err != nil {
		t.Fatal(err)
	}
	if result.Files != 1 || result.Bytes != 6 {
		t.Fatalf("result = %+v, want one file with 6 bytes", result)
	}
	data, err := os.ReadFile(filepath.Join(dest, "dir", "hello.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello\n" {
		t.Fatalf("content = %q", data)
	}
}

func TestExtractRejectsParentPath(t *testing.T) {
	archive := writeTar(t, []tarEntry{{name: "../escape.txt", body: "no"}})
	dest := t.TempDir()
	if _, err := Extract(archive, dest); err == nil {
		t.Fatal("expected parent path rejection")
	}
	escape := filepath.Join(filepath.Dir(dest), "escape.txt")
	if _, err := os.Stat(escape); !os.IsNotExist(err) {
		t.Fatalf("escape file exists: %v", err)
	}
}

func TestParseArgs(t *testing.T) {
	archive, dir, err := parseArgs([]string{"bundle.tar", "--dir", "out"})
	if err != nil {
		t.Fatal(err)
	}
	if archive != "bundle.tar" || dir != "out" {
		t.Fatalf("parseArgs = %q, %q", archive, dir)
	}
	if _, _, err := parseArgs([]string{"bundle.tar"}); err == nil {
		t.Fatal("expected missing --dir error")
	}
}
