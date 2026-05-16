package snapshot

import (
	"bufio"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type exclusionPolicy struct {
	rootGitignore []gitignorePattern
}

type exclusionDecision struct {
	excluded bool
	reason   ExclusionReason
}

type gitignorePattern struct {
	pattern  string
	dirOnly  bool
	anchored bool
}

func newExclusionPolicy(root string) exclusionPolicy {
	return exclusionPolicy{rootGitignore: loadRootGitignore(filepath.Join(root, ".gitignore"))}
}

func (p exclusionPolicy) evaluate(root, fullPath, relPath string, isDir bool) exclusionDecision {
	base := path.Base(relPath)
	if isDir {
		switch base {
		case ".git":
			if relPath == ".git" {
				return exclusionDecision{excluded: true, reason: ExclusionGitDirectory}
			}
			return exclusionDecision{excluded: true, reason: ExclusionNestedGitRepo}
		case "vendor":
			return exclusionDecision{excluded: true, reason: ExclusionVendorDirectory}
		case "node_modules":
			return exclusionDecision{excluded: true, reason: ExclusionNodeModules}
		}

		if relPath != ".git" && hasGitMetadata(fullPath) {
			return exclusionDecision{excluded: true, reason: ExclusionNestedGitRepo}
		}
	}

	if p.matchesRootGitignore(relPath, isDir) {
		return exclusionDecision{excluded: true, reason: ExclusionRootGitignoreRule}
	}
	return exclusionDecision{}
}

func (p exclusionPolicy) matchesRootGitignore(relPath string, isDir bool) bool {
	for _, pattern := range p.rootGitignore {
		if pattern.matches(relPath, isDir) {
			return true
		}
	}
	return false
}

func loadRootGitignore(file string) []gitignorePattern {
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()

	var patterns []gitignorePattern
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		pattern := gitignorePattern{}
		if strings.HasSuffix(line, "/") {
			pattern.dirOnly = true
			line = strings.TrimSuffix(line, "/")
		}
		if strings.HasPrefix(line, "/") {
			pattern.anchored = true
			line = strings.TrimPrefix(line, "/")
		}
		line = filepath.ToSlash(line)
		if line != "" {
			pattern.pattern = line
			patterns = append(patterns, pattern)
		}
	}
	return patterns
}

func (p gitignorePattern) matches(relPath string, isDir bool) bool {
	if p.dirOnly && !isDir {
		return false
	}
	if p.anchored || strings.Contains(p.pattern, "/") {
		return matchGitignorePath(p.pattern, relPath)
	}
	for current := relPath; current != "." && current != "/"; current = path.Dir(current) {
		name := path.Base(current)
		if matchGitignorePath(p.pattern, name) {
			return true
		}
		if current == path.Dir(current) {
			break
		}
	}
	return false
}

func matchGitignorePath(pattern, value string) bool {
	matched, err := path.Match(pattern, value)
	if err == nil && matched {
		return true
	}
	return pattern == value
}

func hasGitMetadata(dir string) bool {
	info, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil && (info.IsDir() || info.Mode().IsRegular())
}
