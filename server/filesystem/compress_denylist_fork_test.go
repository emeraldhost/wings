package filesystem

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// archiveEntries compresses paths from dir on a filesystem with the given
// denylist and returns the names of the entries in the archive.
func denylistArchiveEntries(t *testing.T, denylist []string, files map[string]string, dir string, paths []string) []string {
	t.Helper()
	NewFs()
	root := t.TempDir()
	fs, err := New(root, 0, denylist)
	if err != nil {
		t.Fatal(err)
	}
	fs.isTest = true
	for name, content := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	info, err := fs.CompressFiles(dir, paths)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(root, dir, info.Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, h.Name)
	}
	sort.Strings(got)
	return got
}

// Compressing from a subdirectory honours anchored denylist patterns, and a
// denylisted directory does not appear as an (empty) directory entry.
func TestCompressFilesFromSubdirectorySkipsDenylisted(t *testing.T) {
	got := denylistArchiveEntries(t, []string{"/sub/blocked.txt", "/sub/protected/"}, map[string]string{
		"sub/blocked.txt":     "secret",
		"sub/protected/a.txt": "secret",
		"sub/ok.txt":          "public",
	}, "/sub", []string{"blocked.txt", "protected", "ok.txt"})
	if len(got) != 1 || got[0] != "ok.txt" {
		t.Fatalf("unexpected archive entries: %v", got)
	}
}
