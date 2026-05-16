package snapshot

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSuccessResponseJSONShape(t *testing.T) {
	size := int64(123)
	response := NewSuccessResponse([]Entry{
		{
			Path:                 "cmd/code-survey/main.go",
			EntryType:            EntryTypeFile,
			Classification:       ClassificationSource,
			ClassificationReason: ReasonGoSourceExtension,
			Flags:                EntryFlags{FlagExecutable},
			Language:             "go",
			SizeBytes:            &size,
			Fingerprint: &ContentFingerprint{
				Algorithm: FingerprintSHA256,
				Value:     strings.Repeat("a", 64),
			},
		},
		{
			Path:                 "vendor",
			EntryType:            EntryTypeDirectory,
			Classification:       ClassificationVendor,
			ClassificationReason: ReasonVendorRoot,
			Flags:                EntryFlags{FlagExcluded},
			ExclusionReason:      ExclusionVendorDirectory,
		},
		{
			Path:                 "linked",
			EntryType:            EntryTypeSymlink,
			Classification:       ClassificationUnknown,
			ClassificationReason: ReasonUnknownFallback,
			SymlinkTarget:        "target",
		},
	}, []Warning{
		{
			Code:    WarningUnreadableEntry,
			Path:    "private",
			Message: "entry could not be read",
		},
	})

	got := marshalJSON(t, response)
	want := `{"schemaVersion":1,"entries":[{"path":"cmd/code-survey/main.go","entryType":"file","classification":"source","classificationReason":"go-source-extension","flags":["executable"],"language":"go","sizeBytes":123,"fingerprint":{"algorithm":"sha256","value":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}},{"path":"vendor","entryType":"directory","classification":"vendor","classificationReason":"vendor-root","flags":["excluded"],"exclusionReason":"vendor-directory"},{"path":"linked","entryType":"symlink","classification":"unknown","classificationReason":"unknown-fallback","flags":[],"symlinkTarget":"target"}],"warnings":[{"code":"unreadable-entry","path":"private","message":"entry could not be read"}]}`
	if got != want {
		t.Fatalf("JSON mismatch\ngot:  %s\nwant: %s", got, want)
	}
}

func TestSuccessResponseOmitsEmptyWarningsAndOptionalEntryFields(t *testing.T) {
	response := NewSuccessResponse([]Entry{
		{
			Path:                 "README.md",
			EntryType:            EntryTypeFile,
			Classification:       ClassificationDocumentation,
			ClassificationReason: ReasonMarkdownExtension,
		},
	}, nil)

	got := marshalJSON(t, response)
	want := `{"schemaVersion":1,"entries":[{"path":"README.md","entryType":"file","classification":"documentation","classificationReason":"markdown-extension","flags":[]}]}`
	if got != want {
		t.Fatalf("JSON mismatch\ngot:  %s\nwant: %s", got, want)
	}

	for _, omitted := range []string{"warnings", "language", "sizeBytes", "fingerprint", "exclusionReason", "symlinkTarget"} {
		if strings.Contains(got, omitted) {
			t.Fatalf("JSON %s contains omitted field %q", got, omitted)
		}
	}
}

func TestSuccessResponseNilEntriesEncodeAsEmptyArray(t *testing.T) {
	got := marshalJSON(t, NewSuccessResponse(nil, nil))
	want := `{"schemaVersion":1,"entries":[]}`
	if got != want {
		t.Fatalf("JSON mismatch\ngot:  %s\nwant: %s", got, want)
	}
}

func TestErrorResponseJSONShape(t *testing.T) {
	response := NewErrorResponse(ErrorInvalidWorkspace, "invalid Source Workspace: path is not a directory")

	got := marshalJSON(t, response)
	want := `{"schemaVersion":1,"error":{"code":"invalid-workspace","message":"invalid Source Workspace: path is not a directory"}}`
	if got != want {
		t.Fatalf("JSON mismatch\ngot:  %s\nwant: %s", got, want)
	}
	if strings.Contains(got, "entries") {
		t.Fatalf("error response contains entries: %s", got)
	}
}

func TestEnumValues(t *testing.T) {
	assertValues(t, []string{string(EntryTypeFile), string(EntryTypeDirectory), string(EntryTypeSymlink), string(EntryTypeOther)}, []string{"file", "directory", "symlink", "other"})
	assertValues(t, []string{string(ClassificationDirectory), string(ClassificationSource), string(ClassificationModule), string(ClassificationDocumentation), string(ClassificationConfiguration), string(ClassificationVendor), string(ClassificationArtifact), string(ClassificationUnknown)}, []string{"directory", "source", "module", "documentation", "configuration", "vendor", "artifact", "unknown"})
	assertValues(t, []string{string(FlagTest), string(FlagGenerated), string(FlagBinary), string(FlagExcluded), string(FlagExecutable), string(FlagModuleBoundary)}, []string{"test", "generated", "binary", "excluded", "executable", "module-boundary"})
	assertValues(t, []string{string(ExclusionGitDirectory), string(ExclusionNestedGitRepo), string(ExclusionVendorDirectory), string(ExclusionNodeModules), string(ExclusionRootGitignoreRule)}, []string{"git-directory", "nested-git-repository", "vendor-directory", "node-modules", "root-gitignore-rule"})
	assertValues(t, []string{string(ErrorInvalidWorkspace), string(ErrorInvalidPath)}, []string{"invalid-workspace", "invalid-path"})
	assertValues(t, []string{string(WarningUnreadableEntry)}, []string{"unreadable-entry"})
	assertValues(t, []string{string(FingerprintSHA256)}, []string{"sha256"})
}

func marshalJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return string(data)
}

func assertValues(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len(%v) = %d, want %d", got, len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("value[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
