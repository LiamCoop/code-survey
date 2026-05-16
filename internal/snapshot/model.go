// Package snapshot defines the durable Repository Snapshot JSON contract.
package snapshot

import "encoding/json"

const SchemaVersion = 1

type EntryType string

const (
	EntryTypeFile      EntryType = "file"
	EntryTypeDirectory EntryType = "directory"
	EntryTypeSymlink   EntryType = "symlink"
	EntryTypeOther     EntryType = "other"
)

type EntryClassification string

const (
	ClassificationDirectory     EntryClassification = "directory"
	ClassificationSource        EntryClassification = "source"
	ClassificationModule        EntryClassification = "module"
	ClassificationDocumentation EntryClassification = "documentation"
	ClassificationConfiguration EntryClassification = "configuration"
	ClassificationVendor        EntryClassification = "vendor"
	ClassificationArtifact      EntryClassification = "artifact"
	ClassificationUnknown       EntryClassification = "unknown"
)

type EntryFlag string

const (
	FlagTest           EntryFlag = "test"
	FlagGenerated      EntryFlag = "generated"
	FlagBinary         EntryFlag = "binary"
	FlagExcluded       EntryFlag = "excluded"
	FlagExecutable     EntryFlag = "executable"
	FlagModuleBoundary EntryFlag = "module-boundary"
)

type ClassificationReason string

const (
	ReasonDirectoryFallback         ClassificationReason = "directory-fallback"
	ReasonGoSourceExtension         ClassificationReason = "go-source-extension"
	ReasonGoModuleDescriptor        ClassificationReason = "go-module-descriptor"
	ReasonMarkdownExtension         ClassificationReason = "markdown-extension"
	ReasonDocumentationFilename     ClassificationReason = "documentation-filename"
	ReasonDocumentationDirectory    ClassificationReason = "documentation-directory"
	ReasonGitHubConfiguration       ClassificationReason = "github-configuration"
	ReasonConfigurationFilename     ClassificationReason = "configuration-filename"
	ReasonConfigurationExtension    ClassificationReason = "configuration-extension"
	ReasonVendorRoot                ClassificationReason = "vendor-root"
	ReasonArtifactRoot              ClassificationReason = "artifact-root"
	ReasonBinaryFile                ClassificationReason = "binary-file"
	ReasonFutureContractUnsupported ClassificationReason = "future-contract-unsupported"
	ReasonUnknownFallback           ClassificationReason = "unknown-fallback"
)

type ExclusionReason string

const (
	ExclusionGitDirectory      ExclusionReason = "git-directory"
	ExclusionNestedGitRepo     ExclusionReason = "nested-git-repository"
	ExclusionVendorDirectory   ExclusionReason = "vendor-directory"
	ExclusionNodeModules       ExclusionReason = "node-modules"
	ExclusionRootGitignoreRule ExclusionReason = "root-gitignore-rule"
)

type WarningCode string

const (
	WarningUnreadableEntry WarningCode = "unreadable-entry"
)

type ErrorCode string

const (
	ErrorInvalidWorkspace ErrorCode = "invalid-workspace"
	ErrorInvalidPath      ErrorCode = "invalid-path"
)

type SuccessResponse struct {
	SchemaVersion int       `json:"schemaVersion"`
	Entries       Entries   `json:"entries"`
	Warnings      []Warning `json:"warnings,omitempty"`
}

type ErrorResponse struct {
	SchemaVersion int   `json:"schemaVersion"`
	Error         Error `json:"error"`
}

type Error struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

type Warning struct {
	Code    WarningCode `json:"code"`
	Path    string      `json:"path"`
	Message string      `json:"message"`
}

type Entries []Entry

func (e Entries) MarshalJSON() ([]byte, error) {
	if e == nil {
		return []byte("[]"), nil
	}
	type entries Entries
	return json.Marshal(entries(e))
}

type Entry struct {
	Path                 string               `json:"path"`
	EntryType            EntryType            `json:"entryType"`
	Classification       EntryClassification  `json:"classification"`
	ClassificationReason ClassificationReason `json:"classificationReason"`
	Flags                EntryFlags           `json:"flags"`
	Language             string               `json:"language,omitempty"`
	SizeBytes            *int64               `json:"sizeBytes,omitempty"`
	Fingerprint          *ContentFingerprint  `json:"fingerprint,omitempty"`
	ExclusionReason      ExclusionReason      `json:"exclusionReason,omitempty"`
	SymlinkTarget        string               `json:"symlinkTarget,omitempty"`
}

type EntryFlags []EntryFlag

func (f EntryFlags) MarshalJSON() ([]byte, error) {
	if f == nil {
		return []byte("[]"), nil
	}
	type entryFlags EntryFlags
	return json.Marshal(entryFlags(f))
}

type ContentFingerprint struct {
	Algorithm FingerprintAlgorithm `json:"algorithm"`
	Value     string               `json:"value"`
}

type FingerprintAlgorithm string

const (
	FingerprintSHA256 FingerprintAlgorithm = "sha256"
)

func NewSuccessResponse(entries []Entry, warnings []Warning) SuccessResponse {
	if entries == nil {
		entries = []Entry{}
	}
	return SuccessResponse{
		SchemaVersion: SchemaVersion,
		Entries:       entries,
		Warnings:      warnings,
	}
}

func NewErrorResponse(code ErrorCode, message string) ErrorResponse {
	return ErrorResponse{
		SchemaVersion: SchemaVersion,
		Error: Error{
			Code:    code,
			Message: message,
		},
	}
}
