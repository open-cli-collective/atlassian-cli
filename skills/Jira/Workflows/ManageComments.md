# ManageComments Workflow

View, add, update, and delete comments on Jira issues.

## Intent-to-Flag Mapping

### Action Selection

| User Says | Command | Required |
|-----------|---------|----------|
| "view comments", "list comments", "show comments" | `jtk comments list PROJ-123` | Issue key |
| "add comment", "comment on", "post comment" | `jtk comments add PROJ-123 --body "TEXT"` | Issue key + `--body` text |
| "edit comment", "update comment", "fix comment" | `jtk comments update PROJ-123 COMMENT_ID --body "TEXT" --force` | Issue key + comment ID + `--body` text |
| "delete comment", "remove comment" | `jtk comments delete PROJ-123 COMMENT_ID` | Issue key + comment ID |

## Execute

### List Comments

```bash
jtk comments list PROJ-123
```

Optional: `--max N` to control page size (default 50). Use `--fulltext` to disable truncation of long comment bodies without changing the table shape.

To read bodies with their links and formatting, use `--body-format markdown`: each comment prints as a `PROJ-123 #ID — Author, Date` line followed by its whole body as Markdown, with a blank line between comments. `--body-format adf` prints each body's ADF JSON as stored, which `--body` accepts back as is. Neither takes `--fields`.

Before `comments update`, read the comment with `--body-format adf` when it has images or attachments, mentions you want to keep as mentions, or `\n`, `\t` or `\\` in its printed Markdown: Markdown leaves images out (so the update drops them), turns mentions, status, emoji and dates into plain text, and `--body` reads those backslash sequences as escapes. Otherwise `--body-format markdown` is easier to edit.

### Add Comment

The comment text goes through the **required** `--body` flag (or `-b`):

```bash
jtk comments add PROJ-123 --body "Comment text here"
```

Do **not** pass the comment as a positional argument — it will be rejected with "required flag(s) \"body\" not set".

For multi-line comments, either pass the literal newline in the quoted string, or use the `\n` escape sequence (`--body` supports `\n`, `\t`, `\\`):
```bash
# Literal newlines (works in most shells)
jtk comments add PROJ-123 --body "Line 1
Line 2
Line 3"

# Escape sequences (works everywhere)
jtk comments add PROJ-123 --body "Line 1\nLine 2\nLine 3"
```

### Update Comment

**Agent must confirm with user before calling this command.** It replaces the whole body of an existing comment and the previous body cannot be recovered; the comment keeps its ID and position. `--body` is handled exactly like `comments add`. The command prompts unless `--force` is passed, so after the user confirms, pass `--force`:

```bash
jtk comments update PROJ-123 COMMENT_ID --body "Corrected text" --force
```

Prefer this over delete-and-re-add, which changes the comment ID and moves the comment to the end of the thread. If the user refers to the comment by content or author, list comments first to recover the ID.

### Delete Comment

**Agent must confirm with user before calling this command.** `jtk comments delete` executes immediately with no interactive CLI-level prompt. The operation is destructive and cannot be undone; the agent is responsible for the pre-call confirmation.

```bash
jtk comments delete PROJ-123 COMMENT_ID
```

The `COMMENT_ID` is a numeric ID (e.g., `12345`). If the user refers to the comment by content or author, list comments first (`jtk comments list PROJ-123`) to recover the ID, then delete by ID.

## Output Format

- **List comments:** A table with ID, author, timestamp, and body; `--fulltext` preserves these columns. With `--body-format markdown` or `adf`, one block per comment instead
- **Add comment:** Confirm comment was added with issue key and a snippet of the comment text
- **Update comment:** Same detail block as add, with the unchanged comment ID

## Post-Action

After any action:
1. For list: state total comment count
2. For add: confirm the comment was posted with issue key and author
3. When adding comments, remind user it will be posted as the authenticated user

## Notes

- Comments support Jira wiki markup / markdown depending on instance configuration
- Comment bodies are truncated by default in list output — pass `--fulltext` to see full text
