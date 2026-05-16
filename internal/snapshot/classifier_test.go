package snapshot

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestBuildClassifiesGoSourceModulesAndTestFlags(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "go.mod"), "module example.com/root\n")
	mustWriteFile(t, filepath.Join(root, "main.go"), "package main")
	mustWriteFile(t, filepath.Join(root, "main_test.go"), "package main")
	mustMkdir(t, filepath.Join(root, "testdata"))
	mustWriteFile(t, filepath.Join(root, "testdata", "fixture.go"), "package fixture")
	mustMkdir(t, filepath.Join(root, "nested"))
	mustWriteFile(t, filepath.Join(root, "nested", "go.mod"), "module example.com/nested\n")
	mustWriteFile(t, filepath.Join(root, "nested", "lib.go"), "package lib")

	entries := buildEntries(t, root)
	assertClassified(t, entries["go.mod"], ClassificationModule, ReasonGoModuleDescriptor)
	assertClassified(t, entries["main.go"], ClassificationSource, ReasonGoSourceExtension)
	if entries["main.go"].Language != "go" {
		t.Fatalf("main.go language = %q, want go", entries["main.go"].Language)
	}
	assertClassified(t, entries["main_test.go"], ClassificationSource, ReasonGoSourceExtension)
	assertHasFlag(t, entries["main_test.go"], FlagTest)
	assertHasFlag(t, entries["testdata"], FlagTest)
	assertHasFlag(t, entries["testdata/fixture.go"], FlagTest)
	assertHasFlag(t, entries["nested"], FlagModuleBoundary)
	assertClassified(t, entries["nested/go.mod"], ClassificationModule, ReasonGoModuleDescriptor)
}

func TestBuildClassifiesDocumentation(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "README.md"), "readme")
	mustWriteFile(t, filepath.Join(root, "LICENSE"), "license")
	mustWriteFile(t, filepath.Join(root, "notes.txt"), "generic text")
	mustMkdir(t, filepath.Join(root, "docs"))
	mustWriteFile(t, filepath.Join(root, "docs", "guide.adoc"), "guide")
	mustWriteFile(t, filepath.Join(root, "docs", "api.proto"), "syntax = \"proto3\";")

	entries := buildEntries(t, root)
	assertClassified(t, entries["README.md"], ClassificationDocumentation, ReasonMarkdownExtension)
	assertClassified(t, entries["LICENSE"], ClassificationDocumentation, ReasonDocumentationFilename)
	assertClassified(t, entries["notes.txt"], ClassificationUnknown, ReasonUnknownFallback)
	assertClassified(t, entries["docs"], ClassificationDocumentation, ReasonDocumentationDirectory)
	assertClassified(t, entries["docs/guide.adoc"], ClassificationDocumentation, ReasonDocumentationDirectory)
	assertClassified(t, entries["docs/api.proto"], ClassificationUnknown, ReasonFutureContractUnsupported)
}

func TestBuildClassifiesConfigurationAndGitHub(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, ".github"))
	mustMkdir(t, filepath.Join(root, ".github", "workflows"))
	mustWriteFile(t, filepath.Join(root, ".github", "workflows", "ci.yml"), "name: ci")
	mustWriteFile(t, filepath.Join(root, ".github", "PULL_REQUEST_TEMPLATE.md"), "template")
	mustWriteFile(t, filepath.Join(root, "CODEOWNERS"), "*")
	mustWriteFile(t, filepath.Join(root, "Dockerfile"), "FROM scratch")
	mustWriteFile(t, filepath.Join(root, "compose.yaml"), "services: {}")
	mustWriteFile(t, filepath.Join(root, "Makefile"), "test:")
	mustWriteFile(t, filepath.Join(root, "config.json"), "{}")
	mustWriteFile(t, filepath.Join(root, "settings.toml"), "")

	entries := buildEntries(t, root)
	assertClassified(t, entries[".github"], ClassificationConfiguration, ReasonGitHubConfiguration)
	assertClassified(t, entries[".github/workflows/ci.yml"], ClassificationConfiguration, ReasonGitHubConfiguration)
	assertClassified(t, entries[".github/PULL_REQUEST_TEMPLATE.md"], ClassificationDocumentation, ReasonMarkdownExtension)
	assertClassified(t, entries["CODEOWNERS"], ClassificationConfiguration, ReasonConfigurationFilename)
	assertClassified(t, entries["Dockerfile"], ClassificationConfiguration, ReasonConfigurationFilename)
	assertClassified(t, entries["compose.yaml"], ClassificationConfiguration, ReasonConfigurationFilename)
	assertClassified(t, entries["Makefile"], ClassificationConfiguration, ReasonConfigurationFilename)
	assertClassified(t, entries["config.json"], ClassificationConfiguration, ReasonConfigurationExtension)
	assertClassified(t, entries["settings.toml"], ClassificationConfiguration, ReasonConfigurationExtension)
}

func TestBuildLeavesDeferredContractShellAndSQLUnknown(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "service.proto"), "syntax = \"proto3\";")
	mustWriteFile(t, filepath.Join(root, "openapi.yaml"), "openapi: 3.0.0")
	mustWriteFile(t, filepath.Join(root, "swagger.json"), "{}")
	mustWriteFile(t, filepath.Join(root, "script.sh"), "#!/bin/sh")
	mustWriteFile(t, filepath.Join(root, "schema.sql"), "select 1")

	entries := buildEntries(t, root)
	assertClassified(t, entries["service.proto"], ClassificationUnknown, ReasonFutureContractUnsupported)
	assertClassified(t, entries["openapi.yaml"], ClassificationUnknown, ReasonFutureContractUnsupported)
	assertClassified(t, entries["swagger.json"], ClassificationUnknown, ReasonFutureContractUnsupported)
	assertClassified(t, entries["script.sh"], ClassificationUnknown, ReasonUnknownFallback)
	assertClassified(t, entries["schema.sql"], ClassificationUnknown, ReasonUnknownFallback)
}

func buildEntries(t *testing.T, root string) map[string]Entry {
	t.Helper()
	response, err := Build(root)
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	return entriesByPath(response.Entries)
}

func assertClassified(t *testing.T, entry Entry, classification EntryClassification, reason ClassificationReason) {
	t.Helper()
	if entry.Classification != classification || entry.ClassificationReason != reason {
		t.Fatalf("%s classification = %q/%q, want %q/%q", entry.Path, entry.Classification, entry.ClassificationReason, classification, reason)
	}
}

func assertHasFlag(t *testing.T, entry Entry, flag EntryFlag) {
	t.Helper()
	if !slices.Contains(entry.Flags, flag) {
		t.Fatalf("%s flags = %v, want %q", entry.Path, entry.Flags, flag)
	}
}
