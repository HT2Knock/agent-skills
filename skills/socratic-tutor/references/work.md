# Work topics

A work topic is a business domain or a system in a repository. Read this file
before question 1 of a work session.

## Before question 1

1. Read the repository guide: `AGENTS.md`, `docs/adr/`, `docs/plans/`,
   `docs/dbschema/`, or the equivalent. The guide names the directory that
   holds the answer.
2. Record the subject in the topic frontmatter:
   `repo: <absolute path to the repository>` and `evidence_at: <short sha>`,
   from `git -C <repo> rev-parse --short HEAD`.
3. Read only the part of the repository that the question needs. Start at the
   guide and follow file paths.

At the next session, compare `evidence_at` with the current sha. When the sha
moved, say so, and re-verify the rows you are about to grade. A level changes
only on current evidence.

## Data rule

The notebook is a personal repository. Write paths, table names, endpoint
names, and ticket ids. Describe the shape of a value and the query, and leave
the row, the customer identifier, the campaign value, and the colleague detail
in the repository.
