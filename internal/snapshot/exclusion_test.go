package snapshot

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBuildAppliesHardCodedShallowExclusions(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, ".git"))
	mustWriteFile(t, filepath.Join(root, ".git", "config"), "git internals")
	mustMkdir(t, filepath.Join(root, "vendor"))
	mustWriteFile(t, filepath.Join(root, "vendor", "dep.go"), "package dep")
	mustMkdir(t, filepath.Join(root, "web"))
	mustMkdir(t, filepath.Join(root, "web", "node_modules"))
	mustWriteFile(t, filepath.Join(root, "web", "node_modules", "dep.js"), "dep")

	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	entries := entriesByPath(response.Entries)
	assertExcluded(t, entries[".git"], ExclusionGitDirectory)
	assertExcluded(t, entries["vendor"], ExclusionVendorDirectory)
	assertExcluded(t, entries["web/node_modules"], ExclusionNodeModules)
	if entries["vendor"].Classification != ClassificationVendor {
		t.Fatalf("vendor classification = %q, want vendor", entries["vendor"].Classification)
	}
	if entries["web/node_modules"].Classification != ClassificationVendor {
		t.Fatalf("node_modules classification = %q, want vendor", entries["web/node_modules"].Classification)
	}
	for _, absent := range []string{".git/config", "vendor/dep.go", "web/node_modules/dep.js"} {
		if _, ok := entries[absent]; ok {
			t.Fatalf("excluded child %q was crawled", absent)
		}
	}
}

func TestBuildTreatsNestedGitRepositoryAsExcludedSourceWorkspace(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, "nested"))
	mustMkdir(t, filepath.Join(root, "nested", ".git"))
	mustWriteFile(t, filepath.Join(root, "nested", "main.go"), "package main")

	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	entries := entriesByPath(response.Entries)
	assertExcluded(t, entries["nested"], ExclusionNestedGitRepo)
	if _, ok := entries["nested/main.go"]; ok {
		t.Fatal("nested Git repository contents were crawled")
	}
}

func TestBuildRespectsOnlyRootGitignore(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, ".gitignore"), "ignored-dir/\n*.log\n")
	mustMkdir(t, filepath.Join(root, "ignored-dir"))
	mustWriteFile(t, filepath.Join(root, "ignored-dir", "child.txt"), "ignored")
	mustWriteFile(t, filepath.Join(root, "debug.log"), "ignored log")
	mustMkdir(t, filepath.Join(root, "nested"))
	mustWriteFile(t, filepath.Join(root, "nested", ".gitignore"), "local-only.txt\n")
	mustWriteFile(t, filepath.Join(root, "nested", "local-only.txt"), "included because nested gitignore is ignored")

	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	entries := entriesByPath(response.Entries)
	assertExcluded(t, entries["ignored-dir"], ExclusionRootGitignoreRule)
	assertExcluded(t, entries["debug.log"], ExclusionRootGitignoreRule)
	if entries["ignored-dir"].Classification != ClassificationArtifact {
		t.Fatalf("ignored-dir classification = %q, want artifact", entries["ignored-dir"].Classification)
	}
	if _, ok := entries["ignored-dir/child.txt"]; ok {
		t.Fatal("root .gitignore excluded directory contents were crawled")
	}
	if _, ok := entries["nested/.gitignore"]; !ok {
		t.Fatal("nested .gitignore file was not included")
	}
	if _, ok := entries["nested/local-only.txt"]; !ok {
		t.Fatal("nested .gitignore affected exclusion behavior")
	}
}

func TestBuildDoesNotRespectGitInfoExclude(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, ".git"))
	mustMkdir(t, filepath.Join(root, ".git", "info"))
	mustWriteFile(t, filepath.Join(root, ".git", "info", "exclude"), "ignored-by-info.txt\n")
	mustWriteFile(t, filepath.Join(root, "ignored-by-info.txt"), "included")

	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	entries := entriesByPath(response.Entries)
	if _, ok := entries["ignored-by-info.txt"]; !ok {
		t.Fatal(".git/info/exclude affected exclusion behavior")
	}
}

func TestBuildDoesNotHardExcludeArtifactNamedDirectories(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"dist", "build", "tmp"} {
		mustMkdir(t, filepath.Join(root, dir))
		mustWriteFile(t, filepath.Join(root, dir, "file.txt"), "included")
	}

	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	entries := entriesByPath(response.Entries)
	for _, path := range []string{"dist/file.txt", "build/file.txt", "tmp/file.txt"} {
		if _, ok := entries[path]; !ok {
			t.Fatalf("artifact-looking path %q was hard excluded", path)
		}
	}
}

func assertExcluded(t *testing.T, entry Entry, reason ExclusionReason) {
	t.Helper()
	if entry.ExclusionReason != reason {
		t.Fatalf("%s exclusionReason = %q, want %q", entry.Path, entry.ExclusionReason, reason)
	}
	if !slices.Contains(entry.Flags, FlagExcluded) {
		t.Fatalf("%s flags = %v, want excluded", entry.Path, entry.Flags)
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
