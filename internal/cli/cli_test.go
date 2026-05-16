package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liamcoop/code-survey/internal/snapshot"
)

func TestRootCommandIncludesSnapshotCommand(t *testing.T) {
	cmd := NewRootCommand()
	if _, _, err := cmd.Find([]string{"snapshot"}); err != nil {
		t.Fatalf("snapshot command not found: %v", err)
	}
}

func TestSnapshotDefaultsPathToCurrentDirectory(t *testing.T) {
	tmp := t.TempDir()
	t.Chdir(tmp)
	if err := os.WriteFile("README.md", []byte("hello"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	stdout, stderr, err := executeSnapshot()
	if err != nil {
		t.Fatalf("snapshot returned error: %v", err)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	for _, want := range []string{"Source Workspace: .", "Counts by classification:", "documentation: 1", "README.md type=file class=documentation"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout = %q, want %q", stdout, want)
		}
	}
}

func TestSnapshotAcceptsExplicitDirectoryPath(t *testing.T) {
	tmp := t.TempDir()

	stdout, stderr, err := executeSnapshot(tmp)
	if err != nil {
		t.Fatalf("snapshot returned error: %v", err)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.Contains(stdout, "Source Workspace: "+tmp) {
		t.Fatalf("stdout = %q, want explicit Source Workspace path", stdout)
	}
	if !strings.Contains(stdout, "Entries:") {
		t.Fatalf("stdout = %q, want entry list", stdout)
	}
}

func TestSnapshotAcceptsJSONAndVerboseFlags(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "README.md"), []byte("hello"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	stdout, stderr, err := executeSnapshot("--json", "--verbose", tmp)
	if err != nil {
		t.Fatalf("snapshot returned error: %v", err)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}

	var response struct {
		SchemaVersion int             `json:"schemaVersion"`
		Entries       json.RawMessage `json:"entries"`
	}
	if err := json.Unmarshal([]byte(stdout), &response); err != nil {
		t.Fatalf("stdout is not JSON: %q: %v", stdout, err)
	}
	if response.SchemaVersion != snapshot.SchemaVersion {
		t.Fatalf("schemaVersion = %d, want %d", response.SchemaVersion, snapshot.SchemaVersion)
	}
	if !strings.Contains(string(response.Entries), "fingerprint") {
		t.Fatalf("entries = %s, want JSON snapshot entries unaffected by --verbose", response.Entries)
	}
	if strings.Contains(stdout, "reason=") {
		t.Fatalf("JSON output changed for --verbose: %s", stdout)
	}
}

func TestSnapshotRejectsFilePathWithHumanError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(file, []byte("not a directory"), 0o644); err != nil {
		t.Fatalf("write file fixture: %v", err)
	}

	stdout, stderr, err := executeSnapshot(file)
	if err == nil {
		t.Fatal("snapshot returned nil error, want non-nil")
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty before main handles error", stderr)
	}
	if !strings.Contains(err.Error(), "path is not a directory") {
		t.Fatalf("error = %q, want not-directory guidance", err.Error())
	}
}

func TestSnapshotRejectsFilePathWithJSONError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(file, []byte("not a directory"), 0o644); err != nil {
		t.Fatalf("write file fixture: %v", err)
	}

	stdout, stderr, err := executeSnapshot("--json", file)
	if err == nil {
		t.Fatal("snapshot returned nil error, want non-nil")
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty before main handles error", stderr)
	}

	var response snapshot.ErrorResponse
	if err := json.Unmarshal([]byte(stdout), &response); err != nil {
		t.Fatalf("stdout is not JSON: %q: %v", stdout, err)
	}
	if response.SchemaVersion != snapshot.SchemaVersion {
		t.Fatalf("schemaVersion = %d, want %d", response.SchemaVersion, snapshot.SchemaVersion)
	}
	if response.Error.Code != snapshot.ErrorInvalidWorkspace {
		t.Fatalf("error.code = %q, want invalid-workspace", response.Error.Code)
	}
	if !strings.Contains(response.Error.Message, "path is not a directory") {
		t.Fatalf("error.message = %q, want not-directory guidance", response.Error.Message)
	}
}

func executeSnapshot(args ...string) (stdout string, stderr string, err error) {
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd := newSnapshotCommand(&out, &errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}
