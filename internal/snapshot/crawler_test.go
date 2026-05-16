package snapshot

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
)

func TestBuildOmitsRootAndIncludesNormalizedEntries(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "README.md"), "hello")
	mustMkdir(t, filepath.Join(root, "empty"))
	mustMkdir(t, filepath.Join(root, "nested"))
	mustWriteFile(t, filepath.Join(root, "nested", "File.go"), "package nested")

	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	entries := entriesByPath(response.Entries)
	assertPaths(t, entries, []string{"README.md", "empty", "nested", "nested/File.go"})
	if _, ok := entries["."]; ok {
		t.Fatal("Source Workspace root was included as Repository Entry")
	}
	if entries["nested/File.go"].Path != "nested/File.go" {
		t.Fatalf("path = %q, want slash-normalized case-preserved path", entries["nested/File.go"].Path)
	}
	if entries["empty"].EntryType != EntryTypeDirectory {
		t.Fatalf("empty entryType = %q, want directory", entries["empty"].EntryType)
	}
	if entries["empty"].Classification != ClassificationDirectory {
		t.Fatalf("empty classification = %q, want directory", entries["empty"].Classification)
	}
}

func TestBuildRecordsSymlinkAndDoesNotFollowIt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires extra privileges on Windows")
	}

	root := t.TempDir()
	outside := t.TempDir()
	mustWriteFile(t, filepath.Join(outside, "outside.txt"), "outside")
	if err := os.Symlink(outside, filepath.Join(root, "linked-dir")); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	entries := entriesByPath(response.Entries)
	assertPaths(t, entries, []string{"linked-dir"})
	entry := entries["linked-dir"]
	if entry.EntryType != EntryTypeSymlink {
		t.Fatalf("entryType = %q, want symlink", entry.EntryType)
	}
	if entry.SymlinkTarget != outside {
		t.Fatalf("symlinkTarget = %q, want %q", entry.SymlinkTarget, outside)
	}
	if _, ok := entries["linked-dir/outside.txt"]; ok {
		t.Fatal("crawler followed symlink")
	}
}

func TestInvalidUTF8PathFailsSnapshot(t *testing.T) {
	invalidName := string([]byte{0xff})
	crawler := crawler{root: "/workspace"}

	_, err := crawler.relativePath("/workspace/" + invalidName)
	if err == nil {
		t.Fatal("relativePath returned nil error, want invalid path error")
	}
	var snapshotErr *SnapshotError
	if !errors.As(err, &snapshotErr) {
		t.Fatalf("error type = %T, want *SnapshotError", err)
	}
	if snapshotErr.Code != ErrorInvalidPath {
		t.Fatalf("code = %q, want %q", snapshotErr.Code, ErrorInvalidPath)
	}
	if !strings.Contains(snapshotErr.Message, "not valid UTF-8") || !strings.Contains(snapshotErr.Message, "rename or remove") {
		t.Fatalf("message = %q, want UTF-8 rename/remove guidance", snapshotErr.Message)
	}
}

func TestBuildRejectsFileRoot(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file.txt")
	mustWriteFile(t, file, "not a directory")

	_, err := Build(file)
	if err == nil {
		t.Fatal("Build returned nil error, want invalid workspace error")
	}
	var snapshotErr *SnapshotError
	if !errors.As(err, &snapshotErr) {
		t.Fatalf("error type = %T, want *SnapshotError", err)
	}
	if snapshotErr.Code != ErrorInvalidWorkspace {
		t.Fatalf("code = %q, want %q", snapshotErr.Code, ErrorInvalidWorkspace)
	}
}

func TestBuildRecordsUnsupportedFilesystemEntry(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("FIFO fixture is Unix-specific")
	}

	root := t.TempDir()
	fifo := filepath.Join(root, "pipe")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("mkfifo not available: %v", err)
	}

	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	entry := entriesByPath(response.Entries)["pipe"]
	if entry.EntryType != EntryTypeOther {
		t.Fatalf("entryType = %q, want other", entry.EntryType)
	}
	if entry.Classification != ClassificationUnknown {
		t.Fatalf("classification = %q, want unknown", entry.Classification)
	}
	if entry.Fingerprint != nil {
		t.Fatalf("fingerprint = %#v, want nil", entry.Fingerprint)
	}
}

func entriesByPath(entries []Entry) map[string]Entry {
	byPath := map[string]Entry{}
	for _, entry := range entries {
		byPath[entry.Path] = entry
	}
	return byPath
}

func assertPaths(t *testing.T, entries map[string]Entry, want []string) {
	t.Helper()
	got := make([]string, 0, len(entries))
	for path := range entries {
		got = append(got, path)
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("paths mismatch\ngot:  %v\nwant: %v", got, want)
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
