package snapshot

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"
)

type SnapshotError struct {
	Code    ErrorCode
	Message string
}

func (e *SnapshotError) Error() string { return e.Message }

func Build(root string) (SuccessResponse, error) {
	info, err := os.Stat(root)
	if err != nil {
		return SuccessResponse{}, invalidWorkspace(root, err.Error())
	}
	if !info.IsDir() {
		return SuccessResponse{}, invalidWorkspace(root, "path is not a directory")
	}

	builder := crawler{
		root:            root,
		seen:            map[string]struct{}{},
		items:           []Entry{},
		exclusionPolicy: newExclusionPolicy(root),
	}
	if err := builder.walk(root); err != nil {
		return SuccessResponse{}, err
	}
	return NewSuccessResponse(builder.items, builder.warnings), nil
}

type crawler struct {
	root            string
	seen            map[string]struct{}
	items           []Entry
	warnings        []Warning
	exclusionPolicy exclusionPolicy
}

func (c *crawler) walk(path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		if path == c.root {
			return invalidWorkspace(path, fmt.Sprintf("directory is not readable: %v", err))
		}
		entryPath, pathErr := c.relativePath(path)
		if pathErr != nil {
			return pathErr
		}
		c.warnings = append(c.warnings, Warning{
			Code:    WarningUnreadableEntry,
			Path:    entryPath,
			Message: fmt.Sprintf("entry could not be read: %v", err),
		})
		return nil
	}

	for _, dirEntry := range entries {
		name := dirEntry.Name()
		if !utf8.ValidString(name) {
			return invalidPath(name)
		}

		childPath := filepath.Join(path, name)
		entry, shouldDescend, err := c.entryFor(childPath, dirEntry)
		if err != nil {
			return err
		}
		if entry == nil {
			continue
		}
		if _, exists := c.seen[entry.Path]; exists {
			return &SnapshotError{
				Code:    ErrorInvalidPath,
				Message: fmt.Sprintf("invalid path %q: duplicate normalized Repository Entry path", entry.Path),
			}
		}
		c.seen[entry.Path] = struct{}{}
		c.items = append(c.items, *entry)

		if shouldDescend {
			if err := c.walk(childPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *crawler) entryFor(path string, dirEntry fs.DirEntry) (*Entry, bool, error) {
	relPath, err := c.relativePath(path)
	if err != nil {
		return nil, false, err
	}

	entry := Entry{
		Path:                 relPath,
		Classification:       ClassificationUnknown,
		ClassificationReason: ReasonUnknownFallback,
		Flags:                EntryFlags{},
	}

	modeType := dirEntry.Type()
	switch {
	case modeType&fs.ModeSymlink != 0:
		entry.EntryType = EntryTypeSymlink
		target, err := os.Readlink(path)
		if err == nil {
			entry.SymlinkTarget = target
		}
		classifyEntry(&entry, path)
		return &entry, false, nil
	case dirEntry.IsDir():
		entry.EntryType = EntryTypeDirectory
		classifyEntry(&entry, path)
		decision := c.exclusionPolicy.evaluate(c.root, path, relPath, true)
		if decision.excluded {
			applyExclusion(&entry, decision)
			return &entry, false, nil
		}
		return &entry, true, nil
	case modeType == 0:
		entry.EntryType = EntryTypeFile
		classifyEntry(&entry, path)
		decision := c.exclusionPolicy.evaluate(c.root, path, relPath, false)
		if decision.excluded {
			applyExclusion(&entry, decision)
		}
		info, err := dirEntry.Info()
		if err != nil {
			return nil, false, err
		}
		if err := inspectFile(&entry, path, info); err != nil {
			return nil, false, err
		}
		return &entry, false, nil
	default:
		entry.EntryType = EntryTypeOther
		classifyEntry(&entry, path)
		return &entry, false, nil
	}
}

func applyExclusion(entry *Entry, decision exclusionDecision) {
	entry.Flags = append(entry.Flags, FlagExcluded)
	entry.ExclusionReason = decision.reason
	if decision.reason == ExclusionVendorDirectory || decision.reason == ExclusionNodeModules {
		entry.Classification = ClassificationVendor
		entry.ClassificationReason = ReasonVendorRoot
	} else if decision.reason == ExclusionRootGitignoreRule && entry.EntryType == EntryTypeDirectory {
		entry.Classification = ClassificationArtifact
		entry.ClassificationReason = ReasonArtifactRoot
	}
}

func (c *crawler) relativePath(path string) (string, error) {
	rel, err := filepath.Rel(c.root, path)
	if err != nil {
		return "", &SnapshotError{
			Code:    ErrorInvalidPath,
			Message: fmt.Sprintf("invalid path %q: %v", path, err),
		}
	}
	if rel == "." {
		return "", &SnapshotError{
			Code:    ErrorInvalidPath,
			Message: "invalid path: Source Workspace root is not a Repository Entry",
		}
	}
	normalized := filepath.ToSlash(rel)
	if !utf8.ValidString(normalized) {
		return "", invalidPath(normalized)
	}
	return normalized, nil
}

func invalidWorkspace(path, reason string) *SnapshotError {
	return &SnapshotError{
		Code:    ErrorInvalidWorkspace,
		Message: fmt.Sprintf("invalid Source Workspace %q: %s", path, reason),
	}
}

func invalidPath(path string) *SnapshotError {
	return &SnapshotError{
		Code:    ErrorInvalidPath,
		Message: fmt.Sprintf("invalid path %q: path is not valid UTF-8; rename or remove the path and retry", path),
	}
}
