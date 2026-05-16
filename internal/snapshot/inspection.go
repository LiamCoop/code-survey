package snapshot

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path"
	"slices"
	"strings"
)

const binaryProbeSize = 8000

func inspectFile(entry *Entry, fullPath string, info os.FileInfo) error {
	if entry.EntryType != EntryTypeFile {
		return nil
	}

	size := info.Size()
	entry.SizeBytes = &size
	if info.Mode().Perm()&0o111 != 0 {
		entry.Flags = appendFlag(entry.Flags, FlagExecutable)
	}

	if hasFlag(entry.Flags, FlagExcluded) {
		return nil
	}

	file, err := os.Open(fullPath)
	if err != nil {
		return err
	}
	defer file.Close()

	probe := make([]byte, binaryProbeSize)
	n, err := file.Read(probe)
	if err != nil && err != io.EOF {
		return err
	}
	probe = probe[:n]

	if isBinaryContent(probe) {
		entry.Classification = ClassificationUnknown
		entry.ClassificationReason = ReasonBinaryFile
		entry.Flags = appendFlag(entry.Flags, FlagBinary)
		return nil
	}

	if isGeneratedFilename(entry.Path) || hasGeneratedHeader(probe) {
		entry.Flags = appendFlag(entry.Flags, FlagGenerated)
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return err
	}
	entry.Fingerprint = &ContentFingerprint{
		Algorithm: FingerprintSHA256,
		Value:     hex.EncodeToString(hash.Sum(nil)),
	}
	return nil
}

func isBinaryContent(content []byte) bool {
	return bytes.IndexByte(content, 0) >= 0
}

func isGeneratedFilename(p string) bool {
	base := path.Base(p)
	return strings.HasSuffix(base, ".pb.go") || strings.HasSuffix(base, "_generated.go") || strings.HasSuffix(base, ".gen.go")
}

func hasGeneratedHeader(content []byte) bool {
	prefix := string(content)
	if len(prefix) > 2048 {
		prefix = prefix[:2048]
	}
	for _, line := range strings.Split(prefix, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "//"))
		if strings.HasPrefix(line, "Code generated ") && strings.Contains(line, " DO NOT EDIT") {
			return true
		}
	}
	return false
}

func hasFlag(flags EntryFlags, flag EntryFlag) bool {
	return slices.Contains(flags, flag)
}
