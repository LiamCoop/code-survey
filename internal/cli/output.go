package cli

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/liamcoop/code-survey/internal/snapshot"
)

func writeHumanSnapshot(w io.Writer, workspacePath string, response snapshot.SuccessResponse, verbose bool) error {
	counts := countsByClassification(response.Entries)

	if _, err := fmt.Fprintf(w, "Repository Snapshot\nSource Workspace: %s\nEntries: %d\n\n", workspacePath, len(response.Entries)); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "Counts by classification:"); err != nil {
		return err
	}
	for _, classification := range orderedClassifications() {
		if count := counts[classification]; count > 0 {
			if _, err := fmt.Fprintf(w, "  %s: %d\n", classification, count); err != nil {
				return err
			}
		}
	}

	if len(response.Warnings) > 0 {
		if _, err := fmt.Fprintf(w, "\nWarnings: %d\n", len(response.Warnings)); err != nil {
			return err
		}
	}

	if _, err := fmt.Fprintln(w, "\nEntries:"); err != nil {
		return err
	}
	entries := append([]snapshot.Entry(nil), response.Entries...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	for _, entry := range entries {
		if _, err := fmt.Fprintln(w, formatHumanEntry(entry, verbose)); err != nil {
			return err
		}
	}
	return nil
}

func countsByClassification(entries []snapshot.Entry) map[snapshot.EntryClassification]int {
	counts := map[snapshot.EntryClassification]int{}
	for _, entry := range entries {
		counts[entry.Classification]++
	}
	return counts
}

func orderedClassifications() []snapshot.EntryClassification {
	return []snapshot.EntryClassification{
		snapshot.ClassificationDirectory,
		snapshot.ClassificationSource,
		snapshot.ClassificationModule,
		snapshot.ClassificationDocumentation,
		snapshot.ClassificationConfiguration,
		snapshot.ClassificationVendor,
		snapshot.ClassificationArtifact,
		snapshot.ClassificationUnknown,
	}
}

func formatHumanEntry(entry snapshot.Entry, verbose bool) string {
	parts := []string{
		fmt.Sprintf("%s", entry.Path),
		fmt.Sprintf("type=%s", entry.EntryType),
		fmt.Sprintf("class=%s", entry.Classification),
	}
	if entry.Language != "" {
		parts = append(parts, fmt.Sprintf("language=%s", entry.Language))
	}
	if len(entry.Flags) > 0 {
		parts = append(parts, fmt.Sprintf("flags=%s", joinFlags(entry.Flags)))
	}
	if entry.ExclusionReason != "" {
		parts = append(parts, fmt.Sprintf("exclusion=%s", entry.ExclusionReason))
	}
	if entry.SymlinkTarget != "" {
		parts = append(parts, fmt.Sprintf("target=%s", entry.SymlinkTarget))
	}
	if verbose {
		parts = append(parts, fmt.Sprintf("reason=%s", entry.ClassificationReason))
	}
	return "  " + strings.Join(parts, " ")
}

func joinFlags(flags []snapshot.EntryFlag) string {
	values := make([]string, 0, len(flags))
	for _, flag := range flags {
		values = append(values, string(flag))
	}
	return strings.Join(values, ",")
}
