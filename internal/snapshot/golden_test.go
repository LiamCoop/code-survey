package snapshot

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestRepositorySnapshotJSONGolden(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("golden fixture uses Unix symlink/FIFO behavior")
	}

	root := t.TempDir()
	writeGoldenFixture(t, root)

	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	got := canonicalSnapshotJSON(t, response)

	want := `{
  "schemaVersion": 1,
  "entries": [
    {
      "path": ".git",
      "entryType": "directory",
      "classification": "directory",
      "classificationReason": "directory-fallback",
      "flags": [
        "excluded"
      ],
      "exclusionReason": "git-directory"
    },
    {
      "path": ".github",
      "entryType": "directory",
      "classification": "configuration",
      "classificationReason": "github-configuration",
      "flags": []
    },
    {
      "path": ".github/PULL_REQUEST_TEMPLATE.md",
      "entryType": "file",
      "classification": "documentation",
      "classificationReason": "markdown-extension",
      "flags": [],
      "sizeBytes": 15,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "bd64b938cb66826dec3242fc061baa28a3b0fe38e1b6b5c6778c7e710e43253c"
      }
    },
    {
      "path": ".github/workflows",
      "entryType": "directory",
      "classification": "configuration",
      "classificationReason": "github-configuration",
      "flags": []
    },
    {
      "path": ".github/workflows/ci.yml",
      "entryType": "file",
      "classification": "configuration",
      "classificationReason": "github-configuration",
      "flags": [],
      "sizeBytes": 9,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "559e3b9f2cee0c0809bf40661fff3e2fed2644e1d0e07ce2204ed2ba39ea11b3"
      }
    },
    {
      "path": ".gitignore",
      "entryType": "file",
      "classification": "configuration",
      "classificationReason": "configuration-filename",
      "flags": [],
      "sizeBytes": 12,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "8049e36768d736e909fba547c8b252c6d7980c71f6dbad539eeeb5ac5aedf388"
      }
    },
    {
      "path": "api.pb.go",
      "entryType": "file",
      "classification": "source",
      "classificationReason": "go-source-extension",
      "flags": [
        "generated"
      ],
      "language": "go",
      "sizeBytes": 12,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "75d99e22087438b67ab1768073505b6ad05fa235b57f02efe129400534b6053c"
      }
    },
    {
      "path": "binary.dat",
      "entryType": "file",
      "classification": "unknown",
      "classificationReason": "binary-file",
      "flags": [
        "binary"
      ],
      "sizeBytes": 4
    },
    {
      "path": "cmd",
      "entryType": "directory",
      "classification": "directory",
      "classificationReason": "directory-fallback",
      "flags": []
    },
    {
      "path": "cmd/app",
      "entryType": "directory",
      "classification": "directory",
      "classificationReason": "directory-fallback",
      "flags": []
    },
    {
      "path": "cmd/app/main.go",
      "entryType": "file",
      "classification": "source",
      "classificationReason": "go-source-extension",
      "flags": [],
      "language": "go",
      "sizeBytes": 29,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "55a60bb97151b2b4b680462447ce60ec34511b14fa10d77440c97b9777101566"
      }
    },
    {
      "path": "cmd/app/main_test.go",
      "entryType": "file",
      "classification": "source",
      "classificationReason": "go-source-extension",
      "flags": [
        "test"
      ],
      "language": "go",
      "sizeBytes": 45,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "631d297901ca9b20f602aafd14c5b029afc128a689d5eb5dbd760e88673a909b"
      }
    },
    {
      "path": "config.json",
      "entryType": "file",
      "classification": "configuration",
      "classificationReason": "configuration-extension",
      "flags": [],
      "sizeBytes": 3,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "ca3d163bab055381827226140568f3bef7eaac187cebd76878e0b63e9e442356"
      }
    },
    {
      "path": "dist",
      "entryType": "directory",
      "classification": "artifact",
      "classificationReason": "artifact-root",
      "flags": [
        "excluded"
      ],
      "exclusionReason": "root-gitignore-rule"
    },
    {
      "path": "docs",
      "entryType": "directory",
      "classification": "documentation",
      "classificationReason": "documentation-directory",
      "flags": []
    },
    {
      "path": "docs/generated.go",
      "entryType": "file",
      "classification": "source",
      "classificationReason": "go-source-extension",
      "flags": [
        "generated"
      ],
      "language": "go",
      "sizeBytes": 56,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "43fa972877d555a1306f8f1062a745d96424a5dd4add4cef46d9875bf2ef8b5e"
      }
    },
    {
      "path": "docs/guide.md",
      "entryType": "file",
      "classification": "documentation",
      "classificationReason": "markdown-extension",
      "flags": [],
      "sizeBytes": 8,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "bc553ffe57e544498b12a9865dbf3abc2004c474e349c52c378eaa402287424b"
      }
    },
    {
      "path": "go.mod",
      "entryType": "file",
      "classification": "module",
      "classificationReason": "go-module-descriptor",
      "flags": [],
      "sizeBytes": 32,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "6e9542b178eb0958fa47e7eb9be69c5dceaddb0bd16f51ed3e03b8d2a526842a"
      }
    },
    {
      "path": "go.sum",
      "entryType": "file",
      "classification": "module",
      "classificationReason": "go-module-descriptor",
      "flags": [],
      "sizeBytes": 0,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
      }
    },
    {
      "path": "linked-main.go",
      "entryType": "symlink",
      "classification": "unknown",
      "classificationReason": "unknown-fallback",
      "flags": [],
      "symlinkTarget": "cmd/app/main.go"
    },
    {
      "path": "node_modules",
      "entryType": "directory",
      "classification": "vendor",
      "classificationReason": "vendor-root",
      "flags": [
        "excluded"
      ],
      "exclusionReason": "node-modules"
    },
    {
      "path": "pipe",
      "entryType": "other",
      "classification": "unknown",
      "classificationReason": "unknown-fallback",
      "flags": []
    },
    {
      "path": "testdata",
      "entryType": "directory",
      "classification": "directory",
      "classificationReason": "directory-fallback",
      "flags": [
        "test"
      ]
    },
    {
      "path": "testdata/input.txt",
      "entryType": "file",
      "classification": "unknown",
      "classificationReason": "unknown-fallback",
      "flags": [
        "test"
      ],
      "sizeBytes": 8,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "e80b71cd14d3cbd65f4173abcbfcf01a545dbca32a72d575108b553a648cc96f"
      }
    },
    {
      "path": "vendor",
      "entryType": "directory",
      "classification": "vendor",
      "classificationReason": "vendor-root",
      "flags": [
        "excluded"
      ],
      "exclusionReason": "vendor-directory"
    }
  ]
}`

	if got != want {
		t.Fatalf("golden JSON mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestSnapshotErrorJSONGolden(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "not-a-directory")
	mustWriteFile(t, file, "nope")

	_, err := Build(file)
	if err == nil {
		t.Fatal("Build returned nil error, want error")
	}
	var snapshotErr *SnapshotError
	if !errors.As(err, &snapshotErr) {
		t.Fatalf("error type = %T, want *SnapshotError", err)
	}

	got := canonicalJSON(t, NewErrorResponse(snapshotErr.Code, snapshotErr.Message))
	message := "invalid Source Workspace \"" + file + "\": path is not a directory"
	want := "{\n" +
		"  \"schemaVersion\": 1,\n" +
		"  \"error\": {\n" +
		"    \"code\": \"invalid-workspace\",\n" +
		"    \"message\": " + strconv.Quote(message) + "\n" +
		"  }\n" +
		"}"
	if got != want {
		t.Fatalf("error golden JSON mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestSnapshotUnreadableEntryWarningGolden(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission fixture is Unix-specific")
	}

	root := t.TempDir()
	locked := filepath.Join(root, "locked")
	mustMkdir(t, locked)
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatalf("chmod locked dir: %v", err)
	}
	defer os.Chmod(locked, 0o755)

	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	if len(response.Warnings) != 1 {
		t.Fatalf("warnings = %#v, want one warning", response.Warnings)
	}
	warning := response.Warnings[0]
	if warning.Code != WarningUnreadableEntry || warning.Path != "locked" || !strings.Contains(warning.Message, "entry could not be read") {
		t.Fatalf("warning = %#v, want unreadable-entry for locked", warning)
	}
}

func writeGoldenFixture(t *testing.T, root string) {
	t.Helper()
	mustWriteFile(t, filepath.Join(root, ".gitignore"), "dist/\n*.tmp\n")
	mustMkdir(t, filepath.Join(root, ".git"))
	mustWriteFile(t, filepath.Join(root, ".git", "config"), "ignored")
	mustWriteFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.22\n")
	mustWriteFile(t, filepath.Join(root, "go.sum"), "")
	mustMkdir(t, filepath.Join(root, "cmd"))
	mustMkdir(t, filepath.Join(root, "cmd", "app"))
	mustWriteFile(t, filepath.Join(root, "cmd", "app", "main.go"), "package main\n\nfunc main() {}\n")
	mustWriteFile(t, filepath.Join(root, "cmd", "app", "main_test.go"), "package main\n\nfunc TestMain(t *testing.T) {}\n")
	mustMkdir(t, filepath.Join(root, "testdata"))
	mustWriteFile(t, filepath.Join(root, "testdata", "input.txt"), "fixture\n")
	mustMkdir(t, filepath.Join(root, "docs"))
	mustWriteFile(t, filepath.Join(root, "docs", "guide.md"), "# Guide\n")
	mustWriteFile(t, filepath.Join(root, "docs", "generated.go"), "// Code generated by fixture. DO NOT EDIT.\npackage docs\n")
	mustMkdir(t, filepath.Join(root, ".github"))
	mustMkdir(t, filepath.Join(root, ".github", "workflows"))
	mustWriteFile(t, filepath.Join(root, ".github", "workflows", "ci.yml"), "name: ci\n")
	mustWriteFile(t, filepath.Join(root, ".github", "PULL_REQUEST_TEMPLATE.md"), "# Pull Request\n")
	mustWriteFile(t, filepath.Join(root, "config.json"), "{}\n")
	mustWriteFile(t, filepath.Join(root, "api.pb.go"), "package app\n")
	if err := os.WriteFile(filepath.Join(root, "binary.dat"), []byte{0, 1, 2, 3}, 0o644); err != nil {
		t.Fatalf("write binary.dat: %v", err)
	}
	mustMkdir(t, filepath.Join(root, "vendor"))
	mustWriteFile(t, filepath.Join(root, "vendor", "dep.go"), "package dep\n")
	mustMkdir(t, filepath.Join(root, "node_modules"))
	mustWriteFile(t, filepath.Join(root, "node_modules", "dep.js"), "dep\n")
	mustMkdir(t, filepath.Join(root, "dist"))
	mustWriteFile(t, filepath.Join(root, "dist", "output.txt"), "ignored\n")
	if err := os.Symlink("cmd/app/main.go", filepath.Join(root, "linked-main.go")); err != nil {
		t.Fatalf("create symlink: %v", err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "pipe"), 0o600); err != nil {
		t.Fatalf("create fifo: %v", err)
	}
}

func canonicalSnapshotJSON(t *testing.T, response SuccessResponse) string {
	t.Helper()
	canonical := response
	canonical.Entries = append(Entries(nil), response.Entries...)
	sort.Slice(canonical.Entries, func(i, j int) bool { return canonical.Entries[i].Path < canonical.Entries[j].Path })
	return canonicalJSON(t, canonical)
}

func canonicalJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("json.MarshalIndent: %v", err)
	}
	return string(data)
}
