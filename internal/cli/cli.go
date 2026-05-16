package cli

import (
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/liamcoop/code-survey/internal/snapshot"
	"github.com/spf13/cobra"
)

// NewRootCommand builds the code-survey CLI command tree.
func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "code-survey",
		Short:         "Local-first code intelligence for source workspaces",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.AddCommand(newSnapshotCommand(os.Stdout, os.Stderr))
	return cmd
}

type snapshotOptions struct {
	json    bool
	verbose bool
}

func newSnapshotCommand(stdout, stderr io.Writer) *cobra.Command {
	opts := snapshotOptions{}

	cmd := &cobra.Command{
		Use:           "snapshot [path]",
		Short:         "Inventory a Source Workspace",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) == 1 {
				path = args[0]
			}

			response, err := snapshot.Build(path)
			if err != nil {
				var snapshotErr *snapshot.SnapshotError
				if errors.As(err, &snapshotErr) && opts.json {
					if writeErr := writeJSONError(stdout, snapshotErr); writeErr != nil {
						return writeErr
					}
				}
				return err
			}

			if opts.json {
				encoder := json.NewEncoder(stdout)
				return encoder.Encode(response)
			}

			return writeHumanSnapshot(stdout, path, response, opts.verbose)
		},
	}

	cmd.Flags().BoolVar(&opts.json, "json", false, "emit JSON to stdout")
	cmd.Flags().BoolVar(&opts.verbose, "verbose", false, "include classification reasons in human output")
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	return cmd
}

func writeJSONError(stdout io.Writer, err *snapshot.SnapshotError) error {
	response := snapshot.NewErrorResponse(err.Code, err.Message)
	encoder := json.NewEncoder(stdout)
	return encoder.Encode(response)
}
