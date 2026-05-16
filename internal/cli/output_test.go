package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/liamcoop/code-survey/internal/snapshot"
)

func TestWriteHumanSnapshotShowsCountsAndEntryList(t *testing.T) {
	response := snapshot.NewSuccessResponse([]snapshot.Entry{
		{
			Path:                 "main.go",
			EntryType:            snapshot.EntryTypeFile,
			Classification:       snapshot.ClassificationSource,
			ClassificationReason: snapshot.ReasonGoSourceExtension,
			Flags:                snapshot.EntryFlags{snapshot.FlagGenerated},
			Language:             "go",
			Fingerprint: &snapshot.ContentFingerprint{
				Algorithm: snapshot.FingerprintSHA256,
				Value:     strings.Repeat("a", 64),
			},
		},
		{
			Path:                 "docs",
			EntryType:            snapshot.EntryTypeDirectory,
			Classification:       snapshot.ClassificationDocumentation,
			ClassificationReason: snapshot.ReasonDocumentationDirectory,
		},
	}, nil)

	var out bytes.Buffer
	if err := writeHumanSnapshot(&out, ".", response, false); err != nil {
		t.Fatalf("writeHumanSnapshot returned error: %v", err)
	}
	got := out.String()
	for _, want := range []string{
		"Repository Snapshot",
		"Source Workspace: .",
		"Entries: 2",
		"documentation: 1",
		"source: 1",
		"docs type=directory class=documentation",
		"main.go type=file class=source language=go flags=generated",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("output = %q, want %q", got, want)
		}
	}
	for _, omitted := range []string{"fingerprint", strings.Repeat("a", 64), "classificationReason", "reason="} {
		if strings.Contains(got, omitted) {
			t.Fatalf("output = %q, omitted field %q is present", got, omitted)
		}
	}
}

func TestWriteHumanSnapshotVerboseIncludesClassificationReasons(t *testing.T) {
	response := snapshot.NewSuccessResponse([]snapshot.Entry{
		{
			Path:                 "README.md",
			EntryType:            snapshot.EntryTypeFile,
			Classification:       snapshot.ClassificationDocumentation,
			ClassificationReason: snapshot.ReasonMarkdownExtension,
		},
	}, nil)

	var out bytes.Buffer
	if err := writeHumanSnapshot(&out, ".", response, true); err != nil {
		t.Fatalf("writeHumanSnapshot returned error: %v", err)
	}
	if !strings.Contains(out.String(), "reason=markdown-extension") {
		t.Fatalf("output = %q, want verbose reason", out.String())
	}
}
