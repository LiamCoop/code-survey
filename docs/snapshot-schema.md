# Repository Snapshot schema v1

`code-survey snapshot [path]` inventories a local Source Workspace and emits a Repository Snapshot. The command is read-only: it does not create caches, write snapshot files, or modify the workspace.

`[path]` defaults to `.` and must be a readable directory. The Source Workspace root itself is the frame of reference and is not emitted as a Repository Entry.

## Output modes

Default human output shows:

- the Source Workspace path supplied to the command
- total entry count
- counts by Entry Classification
- a concise flat entry list

Default human output omits Content Fingerprints and Classification Reasons. `--verbose` adds Classification Reasons to human output.

`--json` writes machine-readable JSON to stdout. Diagnostics may be written to stderr. `--verbose --json` is accepted but does not change JSON output.

## Success response

```json
{
  "schemaVersion": 1,
  "entries": [
    {
      "path": "cmd/code-survey/main.go",
      "entryType": "file",
      "classification": "source",
      "classificationReason": "go-source-extension",
      "flags": ["executable"],
      "language": "go",
      "sizeBytes": 1234,
      "fingerprint": {
        "algorithm": "sha256",
        "value": "...64 lowercase hex characters..."
      }
    }
  ],
  "warnings": [
    {
      "code": "unreadable-entry",
      "path": "private/file.go",
      "message": "entry could not be read: permission denied"
    }
  ]
}
```

Fields:

- `schemaVersion` is numeric and is currently `1`.
- `entries` is always present. It is `[]` when the Snapshot Listing is empty.
- `warnings` is omitted when empty.

The success response intentionally omits workspace metadata, absolute workspace roots, summary counts, timestamps, full permission modes, and file contents.

## Error response

When `--json` is set, command failures emit a versioned error response to stdout and exit non-zero:

```json
{
  "schemaVersion": 1,
  "error": {
    "code": "invalid-workspace",
    "message": "invalid Source Workspace \"file.txt\": path is not a directory"
  }
}
```

Error responses omit `entries`.

## Repository Entry fields

Required fields on every entry:

- `path`: normalized relative path within the Source Workspace.
- `entryType`: filesystem entry type.
- `classification`: primary project role.
- `classificationReason`: stable reason code for the classification.
- `flags`: always present, even when empty.

Optional fields:

- `language`: currently `go` for Go source files.
- `sizeBytes`: file size when available for file entries.
- `fingerprint`: Content Fingerprint for included non-binary, non-excluded files.
- `exclusionReason`: present for Excluded Entries.
- `symlinkTarget`: symlink target when readable.

## Path rules

Entry paths are:

- relative to the Source Workspace root
- valid UTF-8 strings
- normalized to `/` separators
- case-preserving
- unique within a Snapshot Listing

The Source Workspace root itself is omitted. Parent relationships are derived from path strings and are not stored.

Entry order is not semantic. Consumers and tests should canonicalize entries by `path` when comparing snapshots.

Invalid UTF-8 paths fail the entire snapshot with `invalid-path`. The remediation is to rename or remove the path.

## Enums

### Entry Type

- `file`
- `directory`
- `symlink`
- `other`

Symlinks are recorded but not followed. Unsupported filesystem entries are represented as `other` with `unknown` classification and no fingerprint.

### Entry Classification

- `directory`
- `source`
- `module`
- `documentation`
- `configuration`
- `vendor`
- `artifact`
- `unknown`

### Entry Flag

- `test`
- `generated`
- `binary`
- `excluded`
- `executable`
- `module-boundary`

Flags are secondary properties. For example, generated Go files remain `source` and receive the `generated` flag.

### Classification Reason

Current v1 reason codes:

- `directory-fallback`
- `go-source-extension`
- `go-module-descriptor`
- `markdown-extension`
- `documentation-filename`
- `documentation-directory`
- `github-configuration`
- `configuration-filename`
- `configuration-extension`
- `vendor-root`
- `artifact-root`
- `binary-file`
- `future-contract-unsupported`
- `unknown-fallback`

### Exclusion Reason

- `git-directory`
- `nested-git-repository`
- `vendor-directory`
- `node-modules`
- `root-gitignore-rule`

### Error Code

- `invalid-workspace`: the requested Source Workspace is missing, unreadable, or not a directory.
- `invalid-path`: a Repository Entry path cannot be represented safely, including invalid UTF-8.

### Warning Code

- `unreadable-entry`: a non-fatal entry read failure occurred; the entry is omitted and a warning is emitted.

### Fingerprint Algorithm

- `sha256`

Fingerprints are emitted only for included non-binary, non-excluded files. File contents are never stored.

## Classification rules and limitations

Snapshotting is intentionally lightweight in v1. It does not parse Go files, extract packages, imports, symbols, definitions, references, or AST data.

Go-specific behavior:

- `.go` files classify as `source` with `language: go`.
- `go.mod` and `go.sum` classify as `module`.
- Directories containing `go.mod` or `go.sum` receive `module-boundary`.
- `_test.go` files and descendants of `testdata` receive `test`.

Documentation behavior:

- Markdown files classify as `documentation`.
- Known documentation names such as `README`, `LICENSE`, `NOTICE`, `CHANGELOG`, and `AUTHORS` classify as `documentation`.
- `docs`, `doc`, and `documentation` directories classify as `documentation`; non-binary descendants inherit documentation classification unless a stronger rule applies.
- Generic `.txt` files remain `unknown` unless another rule applies.

Configuration behavior:

- `.github` content defaults to `configuration`, but Markdown under `.github` remains `documentation`.
- CI files, `CODEOWNERS`, `Dockerfile`, compose files, `Makefile`, and generic JSON/YAML/TOML classify as `configuration` unless deliberately reserved for future contract support.

Deferred contract behavior:

- `.proto` files are `unknown` in v1.
- recognized OpenAPI and Swagger files are `unknown` in v1.
- These are candidates for a future contract or boundary classification.

Other deferred source types:

- shell scripts remain `unknown` in v1.
- SQL files remain `unknown` in v1.

Binary files classify as `unknown`, receive `binary`, and do not receive fingerprints, even under documentation directories.

Generated detection is limited to the standard `Code generated ... DO NOT EDIT` header and conservative Go filename patterns: `*.pb.go`, `*_generated.go`, and `*.gen.go`. `go:generate` directives do not imply generated.

## Exclusion behavior

Excluded Entries are recorded shallowly with `excluded` and one `exclusionReason`; their contents are not crawled or fingerprinted.

Hard-coded shallow exclusions:

- `.git`
- nested Git repository roots
- `vendor`
- `node_modules`

Only the workspace-root `.gitignore` affects exclusions in v1. Nested `.gitignore` files are included as configuration entries but do not affect exclusion behavior. `.git/info/exclude` and global Git ignore rules are not respected.

Artifact-looking directories are not hard-excluded by name. They are excluded only when the root `.gitignore` excludes them.
