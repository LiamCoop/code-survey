# code-survey

code-survey is a local-first code intelligence context for understanding the structure and relationships inside a source repository.

## Language

**Repository Snapshot**:
A point-in-time inventory of the relevant directories and files within a source workspace.
_Avoid_: directory reference structure, crawl output

**Source Workspace**:
A local directory selected as the root of code-survey analysis, whether or not it is managed by Git.
_Avoid_: Git repository, project folder

**Repository Entry**:
A directory or file recorded as part of a Repository Snapshot, identified by its normalized relative path within the repository.
_Avoid_: node, item

**Snapshot Listing**:
The flat collection of Repository Entries that forms the durable representation of a Repository Snapshot.
_Avoid_: tree, parsed structure

**Content Fingerprint**:
A digest that identifies the byte content of an included file without storing the content itself.
_Avoid_: file contents, checksum

**Entry Type**:
The filesystem type of a Repository Entry: file, directory, symlink, or other.
_Avoid_: Entry Classification, role

**Entry Classification**:
The primary category describing the broad role of a Repository Entry within the repository: directory, source, module, documentation, configuration, vendor, artifact, or unknown.
_Avoid_: file type, kind, test

**Entry Flag**:
A secondary marker describing an additional property of a Repository Entry, such as test, generated, binary, excluded, executable, or module-boundary.
_Avoid_: secondary classification

**Classification Reason**:
A documented reason code explaining why a Repository Entry received its Entry Classification.
_Avoid_: free-text explanation

**Exclusion Reason**:
A documented reason code explaining why a Repository Entry is an Excluded Entry.
_Avoid_: ignore reason

**Snapshot Warning**:
A non-fatal issue encountered while producing a Repository Snapshot that does not correspond to a Repository Entry.
_Avoid_: partial entry

**Excluded Entry**:
A Repository Entry whose existence is recorded but whose contents are not included in the Repository Snapshot.
_Avoid_: skipped path, omitted entry

**Exclusion Rule**:
A rule that determines whether a Repository Entry should be represented shallowly instead of fully included.
_Avoid_: ignore rule, skip rule

**Module Boundary**:
A Repository Entry that declares the root of a language or build module within a Source Workspace.
_Avoid_: package boundary, project boundary

## Relationships

- A **Repository Snapshot** describes exactly one **Source Workspace** at one point in time.
- A **Repository Snapshot** contains exactly one **Snapshot Listing**.
- A **Snapshot Listing** contains one or more **Repository Entries**, excluding the **Source Workspace** root itself.
- A **Repository Entry** is identified by its normalized relative path within the repository.
- Each **Repository Entry** has exactly one **Entry Type**.
- An included non-binary file **Repository Entry** may have exactly one **Content Fingerprint**.
- A binary file **Repository Entry** has unknown **Entry Classification** and a binary **Entry Flag**.
- A test source **Repository Entry** has source **Entry Classification** and a test **Entry Flag**.
- Each **Repository Entry** has exactly one **Entry Classification**.
- Each **Repository Entry** has exactly one **Classification Reason**.
- Each **Repository Entry** may have zero or more **Entry Flags**.
- An **Excluded Entry** is represented shallowly within a **Repository Snapshot**.
- An **Excluded Entry** has exactly one **Exclusion Reason**.
- A **Snapshot Warning** describes a non-fatal issue without creating a **Repository Entry**.
- An **Exclusion Rule** can produce an **Excluded Entry**.
- A **Source Workspace** may contain zero or more **Module Boundaries**.

## Example dialogue

> **Dev:** "Is a generated Go file source or generated?"
> **Domain expert:** "Its **Entry Classification** is source, and generated is represented as an **Entry Flag**."

## Flagged ambiguities

- "excluded" does not mean absent from the **Repository Snapshot** — resolved: an **Excluded Entry** is recorded shallowly without including its contents.
- "ignore rule" was used for rules that affect snapshot depth — resolved: use **Exclusion Rule** because excluded entries still appear in the snapshot.
- "flat parsed structure" was used to describe the snapshot representation — resolved: use **Snapshot Listing** because parsing source files is a later concern.
- "repository" does not require Git metadata — resolved: use **Source Workspace** for the local analysis root, whether or not it is managed by Git.
- The **Source Workspace** root is the frame of reference for a **Repository Snapshot**, not a **Repository Entry** within it.
- Nested Git repositories are separate **Source Workspaces** by default, but nested language modules are **Module Boundaries** within the current **Source Workspace**.

- "directory reference structure" was used to mean **Repository Snapshot** — resolved: use **Repository Snapshot** for the point-in-time inventory of relevant repository files and directories.
- "test" was considered as an **Entry Classification** — resolved: test is an **Entry Flag** because test files are still source or documentation entries.
