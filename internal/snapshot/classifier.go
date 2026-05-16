package snapshot

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

func classifyEntry(entry *Entry, fullPath string) {
	if entry.EntryType == EntryTypeDirectory {
		classifyDirectory(entry, fullPath)
		applyTestFlag(entry)
		return
	}
	if entry.EntryType != EntryTypeFile {
		applyTestFlag(entry)
		return
	}

	base := path.Base(entry.Path)
	lowerBase := strings.ToLower(base)
	ext := strings.ToLower(path.Ext(base))

	switch {
	case base == "go.mod" || base == "go.sum":
		entry.Classification = ClassificationModule
		entry.ClassificationReason = ReasonGoModuleDescriptor
	case ext == ".go":
		entry.Classification = ClassificationSource
		entry.ClassificationReason = ReasonGoSourceExtension
		entry.Language = "go"
	case isMarkdownExtension(ext):
		entry.Classification = ClassificationDocumentation
		entry.ClassificationReason = ReasonMarkdownExtension
	case isDocumentationFilename(lowerBase):
		entry.Classification = ClassificationDocumentation
		entry.ClassificationReason = ReasonDocumentationFilename
	case isFutureContractFile(lowerBase, ext):
		entry.Classification = ClassificationUnknown
		entry.ClassificationReason = ReasonFutureContractUnsupported
	case isDocumentationDescendant(entry.Path):
		entry.Classification = ClassificationDocumentation
		entry.ClassificationReason = ReasonDocumentationDirectory
	case isGitHubDescendant(entry.Path):
		entry.Classification = ClassificationConfiguration
		entry.ClassificationReason = ReasonGitHubConfiguration
	case isConfigurationFilename(lowerBase):
		entry.Classification = ClassificationConfiguration
		entry.ClassificationReason = ReasonConfigurationFilename
	case isConfigurationExtension(ext):
		entry.Classification = ClassificationConfiguration
		entry.ClassificationReason = ReasonConfigurationExtension
	default:
		entry.Classification = ClassificationUnknown
		entry.ClassificationReason = ReasonUnknownFallback
	}

	applyTestFlag(entry)
}

func classifyDirectory(entry *Entry, fullPath string) {
	base := strings.ToLower(path.Base(entry.Path))
	switch {
	case isDocumentationDirectory(base):
		entry.Classification = ClassificationDocumentation
		entry.ClassificationReason = ReasonDocumentationDirectory
	case base == ".github" || isGitHubDescendant(entry.Path):
		entry.Classification = ClassificationConfiguration
		entry.ClassificationReason = ReasonGitHubConfiguration
	default:
		entry.Classification = ClassificationDirectory
		entry.ClassificationReason = ReasonDirectoryFallback
	}

	if hasGoModuleDescriptor(fullPath) {
		entry.Flags = appendFlag(entry.Flags, FlagModuleBoundary)
	}
}

func applyTestFlag(entry *Entry) {
	if isGoTestFile(entry.Path) || isTestdataDescendant(entry.Path) {
		entry.Flags = appendFlag(entry.Flags, FlagTest)
	}
}

func appendFlag(flags EntryFlags, flag EntryFlag) EntryFlags {
	if slices.Contains(flags, flag) {
		return flags
	}
	return append(flags, flag)
}

func isGoTestFile(p string) bool {
	return strings.HasSuffix(path.Base(p), "_test.go")
}

func isTestdataDescendant(p string) bool {
	return slices.Contains(strings.Split(p, "/"), "testdata")
}

func isMarkdownExtension(ext string) bool {
	return ext == ".md" || ext == ".markdown"
}

func isDocumentationFilename(lowerBase string) bool {
	name := strings.TrimSuffix(lowerBase, path.Ext(lowerBase))
	switch name {
	case "license", "licence", "notice", "changelog", "changes", "authors", "contributors", "copying", "readme":
		return true
	default:
		return false
	}
}

func isDocumentationDirectory(lowerBase string) bool {
	return lowerBase == "docs" || lowerBase == "doc" || lowerBase == "documentation"
}

func isDocumentationDescendant(p string) bool {
	for _, part := range strings.Split(path.Dir(p), "/") {
		if isDocumentationDirectory(strings.ToLower(part)) {
			return true
		}
	}
	return false
}

func isGitHubDescendant(p string) bool {
	parts := strings.Split(p, "/")
	return len(parts) > 0 && parts[0] == ".github"
}

func isConfigurationFilename(lowerBase string) bool {
	if lowerBase == ".gitignore" || lowerBase == "codeowners" || lowerBase == "dockerfile" || lowerBase == "makefile" {
		return true
	}
	return strings.HasPrefix(lowerBase, "docker-compose.") || strings.HasPrefix(lowerBase, "compose.")
}

func isConfigurationExtension(ext string) bool {
	switch ext {
	case ".json", ".yaml", ".yml", ".toml":
		return true
	default:
		return false
	}
}

func isFutureContractFile(lowerBase, ext string) bool {
	if ext == ".proto" {
		return true
	}
	name := strings.TrimSuffix(lowerBase, ext)
	return name == "openapi" || name == "swagger"
}

func hasGoModuleDescriptor(dir string) bool {
	for _, name := range []string{"go.mod", "go.sum"} {
		info, err := os.Lstat(filepath.Join(dir, name))
		if err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	return false
}
