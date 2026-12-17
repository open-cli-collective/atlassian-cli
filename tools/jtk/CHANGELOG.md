# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- **Breaking:** Removed global `--extended` and `issues list/search --all-fields`. Use explicit `--fields`; `--fulltext` controls truncation only. ([#455](https://github.com/open-cli-collective/atlassian-cli/issues/455))
- **Breaking:** Pagination and continuation prose now goes to stderr, keeping `--id` stdout identifier-only. `--max` is a positive single-page size; issue list/search no longer auto-exhaust pages. ([#455](https://github.com/open-cli-collective/atlassian-cli/issues/455))
- **Breaking:** `comments list --fulltext` now preserves table shape and only disables truncation; deprecated `--no-truncate` aliases were removed. Sprint-name filters now fail closed on ambiguous or unresolved names. Automation export now validates and deterministically formats API JSON. ([#455](https://github.com/open-cli-collective/atlassian-cli/issues/455))
- **Breaking:** Short alias for `--file` renamed from `-f` to `-F` on `attachments add`, `automation create`, and `automation update`. `-f` continues to mean `--field` on field-setting commands (`issues create`/`update`, `transitions do`). No back-compat alias. ([#339](https://github.com/open-cli-collective/atlassian-cli/issues/339))
- Default page size for paginated commands converged to 50: `issues list` and `issues search` were 25, `users search` was 10. `users search` and `dashboards list` also gain the `-m` short alias for `--max`. ([#340](https://github.com/open-cli-collective/atlassian-cli/issues/340))
- `links types`, `issues types`, `boards list`, `sprints list`, and `users get` now serve from the local instance cache by default — removes per-command API calls in the most common paths. Run `jtk refresh` to update. ([#328](https://github.com/open-cli-collective/atlassian-cli/pull/328), [#329](https://github.com/open-cli-collective/atlassian-cli/pull/329), [#330](https://github.com/open-cli-collective/atlassian-cli/pull/330))

### Added

- `--body-format text|markdown|adf` on `issues get` and `comments list`. `markdown` prints the whole description or comment bodies as Markdown with link URLs, bold, italic, strikethrough, code, headings, numbered lists, quotes and tables, which `issues update --description` and `comments add`/`update --body` turn back into the same document unless the Markdown holds `\n`, `\t` or `\\`, which those flags read as escapes; mentions, status, emoji and dates print as their text, panels as their content, and images, files and macros are left out (`issues update` keeps a description's images; `comments update` drops a comment's). `adf` prints the ADF JSON as Jira returned it, on one line, which those flags accept as is. Both print each comment as a block instead of a table row, and cannot be combined with `--fields`. `text`, the default, is unchanged. ([#517](https://github.com/open-cli-collective/atlassian-cli/issues/517))
- `--custom-fields` on `issues create`, `issues update`, `issues assign` and `transitions do` appends the issue's non-empty custom fields to the post-write view, matching `issues get --custom-fields`. ([#503](https://github.com/open-cli-collective/atlassian-cli/pull/503))
- `comments update <issue-key> <comment-id> --body` replaces the body of an existing comment in place, with the same markdown, escape-sequence, and raw ADF handling as `comments add`. Prompts for confirmation because the previous body is not recoverable; `--force` skips the prompt. ([#498](https://github.com/open-cli-collective/atlassian-cli/issues/498))
- Raw ADF JSON passthrough for `--description` (`issues create`/`update`), `--body` (`comments add`), and rich-text `--field` overrides: a value that parses as `{"type":"doc","version":1,...}` with content is sent as a structured ADF document instead of going through markdown conversion, so documents with node types markdown can't express (e.g. `inlineCard` smart links) can be written directly. ([#486](https://github.com/open-cli-collective/atlassian-cli/pull/486))
- `issues get` now accepts multiple issue keys and renders a summary table for the batch. ([#327](https://github.com/open-cli-collective/atlassian-cli/pull/327))
- `issues check <issue-key>` subcommand to audit an issue for populated/missing field values, with `--require` (hard-fail) and `--warn` (advisory) flags. A curated default warn-list (Summary, Description, Assignee, Priority, Labels, Story Points, Sprint, Components, Fix Version/s) applies when no flags are passed. Useful as a transition guardrail or CI step.
- `users get <account-id>` subcommand to look up a user by account ID ([#189](https://github.com/open-cli-collective/atlassian-cli/pull/189))
- `--assignee none` on `issues update` and `--field assignee=null` to unassign issues ([#187](https://github.com/open-cli-collective/atlassian-cli/pull/187))
- `--field` flag accumulates repeated values for the same key, enabling multi-checkbox and multi-select custom fields ([#186](https://github.com/open-cli-collective/atlassian-cli/pull/186))
- `--fields` flag on `issues list` and `issues search` for explicit field selection ([#180](https://github.com/open-cli-collective/atlassian-cli/pull/180))
- Automation rule builder module for constructing rule JSON programmatically with a fluent Go API ([#174](https://github.com/open-cli-collective/atlassian-cli/pull/174))
- Service account support with bearer auth (`--auth-method bearer`) for scoped API tokens ([#171](https://github.com/open-cli-collective/atlassian-cli/pull/171))
- Cursor-based pagination with `--next-page-token` and lightweight fields (`--full`) for `issues list` and `issues search` ([#168](https://github.com/open-cli-collective/atlassian-cli/pull/168))
- `dashboards` command group: `list`, `get`, `create`, `delete`, `gadgets list`, `gadgets remove` ([#165](https://github.com/open-cli-collective/atlassian-cli/pull/165))
- `links` command group for issue links: `list`, `create`, `delete`, `types` ([#164](https://github.com/open-cli-collective/atlassian-cli/pull/164))
- `--type` flag on `issues update` to change issue type via the bulk move API ([#163](https://github.com/open-cli-collective/atlassian-cli/pull/163))
- `\n`, `\t`, `\\` escape sequence handling in `--description` flag ([#162](https://github.com/open-cli-collective/atlassian-cli/pull/162))
- `--assignee` flag on `issues create` and `issues update` (accepts account ID, email, or `"me"`) ([#142](https://github.com/open-cli-collective/atlassian-cli/pull/142))
- `--parent` flag on `issues create` and `issues update` ([#139](https://github.com/open-cli-collective/atlassian-cli/pull/139))
- `fields` command group for custom field management: `create`, `delete` (trash), `restore`, `contexts` (list/create/delete), and `options` (list/add/update/delete) ([#155](https://github.com/open-cli-collective/atlassian-cli/issues/155))
- `projects create`, `update`, `delete`, `restore`, `types` commands for full project management ([#106](https://github.com/open-cli-collective/atlassian-cli/pull/106))
- `automation create` command to create rules from JSON files ([#79](https://github.com/open-cli-collective/atlassian-cli/pull/79))
- `automation enable`, `disable`, `update`, `export` commands for full automation rule management ([#76](https://github.com/open-cli-collective/atlassian-cli/pull/76))
- `--full` flag on `issues get` and `comments list` to show full content without truncation ([#72](https://github.com/open-cli-collective/atlassian-cli/pull/72))
- `init` command for guided setup wizard ([#48](https://github.com/open-cli-collective/atlassian-cli/pull/48))
- `issues move` command to move issues between projects ([#51](https://github.com/open-cli-collective/atlassian-cli/pull/51))
- `attachments` commands: list, add, get, delete ([#50](https://github.com/open-cli-collective/atlassian-cli/pull/50))
- Wiki markup detection and automatic conversion to ADF ([#49](https://github.com/open-cli-collective/atlassian-cli/pull/49))
- `issues field-options` command to list allowed values for select fields ([#36](https://github.com/open-cli-collective/jira-ticket-cli/pull/36))
- `issues types` command to list valid issue types per project ([#22](https://github.com/open-cli-collective/jira-ticket-cli/pull/22))
- `users search` command for finding account IDs by name/email ([#34](https://github.com/open-cli-collective/jira-ticket-cli/pull/34))
- Show required fields for transitions in `transitions list --fields` ([#35](https://github.com/open-cli-collective/jira-ticket-cli/pull/35))
- Include custom fields in issue JSON output ([#37](https://github.com/open-cli-collective/jira-ticket-cli/pull/37))

### Changed

- Consolidated markdown-to-ADF conversion into shared package ([#74](https://github.com/open-cli-collective/atlassian-cli/pull/74))
- Improved init/config UX with huh forms and --force flag on clear ([#55](https://github.com/open-cli-collective/atlassian-cli/pull/55))
- **Binary renamed to `jtk`** - The CLI binary is now `jtk` (short for jira-ticket-cli). Install via `brew install jira-ticket-cli`, run with `jtk`. ([#41](https://github.com/open-cli-collective/jira-ticket-cli/pull/41))
- Module path migrated to `github.com/open-cli-collective/jira-ticket-cli` ([#39](https://github.com/open-cli-collective/jira-ticket-cli/pull/39))

### Fixed

- Text in angle brackets in issue and comment text is no longer lost. `Use <x> as placeholder` was stored as `Use  as placeholder`, `List<String>` as `List`, and a paragraph holding only `<ticket-key>` disappeared, because markdown reads them as HTML tags and the converter dropped HTML. HTML is now kept as the text it was written as, since ADF cannot render it. This is a visible change: real HTML tags such as `<span>`, `<br>` and `<!-- … -->` now show as text instead of being dropped. A wiki citation `??text??` is now written in italics; it used to become a `<cite>` tag, which the converter dropped.
- A command that asks for confirmation (`comments update`, `issues delete`, `projects delete`, `automation delete`, the `fields` deletes and `config clear`) now fails with a `--force` hint when stdin is not a terminal. It used to wait on an open pipe, or read end-of-input as "no", print a cancel message and exit 0, so a script or agent read the cancelled command as a success.
- Text inside code spans and code blocks now reaches Jira as written. A markdown body with `{{...}}` in code, such as a GitHub Actions `${{ secrets.X }}`, was read as wiki monospace and stored with its braces and code mark lost. When a body is wiki markup, the code in `{code}`, `{noformat}` and `{{...}}` keeps its text too, where headings, lists, links and `-strike-` used to be converted inside it.
- A failed `attachments get` no longer prints the signed media URL it was redirected to. An error shows a URL without its query and userinfo.
- `-v` no longer logs the bodies of `automation create` and `automation update`, which can hold secrets.
- Issue and comment text with inline code inside bold, italic or strikethrough (`` **run `make`** ``) is now accepted. The code span used to keep the outer marks, which ADF forbids next to `code`, so Jira rejected the request and nothing was created or posted. The code span now keeps only a link.
- Markdown escapes and entities in issue and comment text now decode, so `\_` is stored as `_` and `&gt;` as `>`. Code spans and code blocks keep them as written.
- Lines joined by a single newline in issue and comment text no longer run together (`line one` + `line two` became `line oneline two`); they are separated by a space, as markdown renders them. A hard line break after inline code is no longer dropped.
- `development get` now returns every pull request linked to an issue instead of stopping at 100. Jira's dev-status detail API caps its response at 100 and ignores paging parameters, so pull requests are now paged from Jira's Graph Store issue-to-PR relationship, with dev-status kept as a fallback that reports `100+` and warns on stderr when it may be truncated. The repository column also now comes from each pull request instead of repeating the first one's repository for every row.
- `config show` now reports values set in the shared `atlassian-cli/config.yml` store (url, email, default project) with their shared source, and its path row names the config file the runtime actually reads, including the prior shared location on macOS before `jtk init` relocates it. Previously these rows showed `-` and the legacy per-tool path even though jtk used the shared values. Thanks to @jurij for the fix. ([#483](https://github.com/open-cli-collective/atlassian-cli/pull/483))
- Smart links and mentions no longer disappear from `issues get` descriptions, comment output, and rich-text custom field values. Inline and block cards now render as their URL and mentions as their display text; previously they rendered as empty text. ([#495](https://github.com/open-cli-collective/atlassian-cli/pull/495))
- `issues update --description` no longer deletes images and attachments embedded in the stored description. Text input now keeps the existing media blocks, appended after the new text, and the update stops with an error instead of writing if the current description cannot be read. Raw ADF input still replaces the description exactly. Thanks to @tio-foosy, who proposed media preservation in [#407](https://github.com/open-cli-collective/atlassian-cli/pull/407). ([#488](https://github.com/open-cli-collective/atlassian-cli/issues/488))
- Rich-text (paragraph) custom fields now render in `issues get --fields`, `issues get --custom-fields`, `issues fields <key>`, and `issues list/search --fields`, and count as populated in `issues check`. The v3 API returns these fields as ADF documents, which were previously shown as `-`, omitted, or reported as missing. Thanks to @tio-foosy, who proposed the same fix in [#407](https://github.com/open-cli-collective/atlassian-cli/pull/407). ([#493](https://github.com/open-cli-collective/atlassian-cli/pull/493))
- `jtk issues create --field components=<id-or-name>` and `--field fixVersions=<id-or-name>` now work. Previously the array formatter only handled multi-checkbox (`option` items) and fell through to a plain string array for component and version items, which Jira rejects with `The list contains an invalid value`. Multi-value via repeated `--field` accumulates as expected. Thanks to @romiguelangel for the fix. ([#227](https://github.com/open-cli-collective/atlassian-cli/issues/227))
- `--field "key = value"` (whitespace around `=`) now parses correctly. ([#326](https://github.com/open-cli-collective/atlassian-cli/pull/326))
- `issues move` and `issues update --type` no longer rely on string-matching the API error message to detect 404s — uses the structured error code instead, eliminating false negatives if Jira reword the message. ([#334](https://github.com/open-cli-collective/atlassian-cli/pull/334))
- `--verbose` now logs the outbound request JSON body and any 4xx/5xx response body (each truncated at 4 KB), surfacing field-level Jira errors that previously appeared only as opaque codes like `INVALID_INPUT`. ([#325](https://github.com/open-cli-collective/atlassian-cli/issues/325))
- Empty fenced/indented code blocks and empty table cells no longer produce invalid ADF text nodes with empty content.
- `jtk issues move --no-wait` and `--no-notify` now parse correctly. Previously the help text mentioned them but pflag did not register the negations, so they failed with "unknown flag". ([#342](https://github.com/open-cli-collective/atlassian-cli/issues/342))
- `\n`, `\t`, `\\` escape sequences now work in `comments add --body` ([#188](https://github.com/open-cli-collective/atlassian-cli/pull/188))
- `issues search` and `issues list` with `-o json` now return all fields including custom fields by default ([#180](https://github.com/open-cli-collective/atlassian-cli/pull/180))
- Wiki markup conversion no longer mangles hyphens and tildes ([#178](https://github.com/open-cli-collective/atlassian-cli/pull/178))
- `--field parent=PROJ-123` and issuelink-type custom fields now format correctly instead of producing a `"data was not an object"` API error ([#140](https://github.com/open-cli-collective/atlassian-cli/pull/140))
- `config show -o json` no longer appends trailing plain text after JSON body ([#124](https://github.com/open-cli-collective/atlassian-cli/pull/124))
- `projects create` success message uses the input name instead of the empty API response name ([#121](https://github.com/open-cli-collective/atlassian-cli/pull/121))
- `ProjectDetail.ID` uses `json.Number` to handle numeric API responses ([#116](https://github.com/open-cli-collective/atlassian-cli/pull/116))
- Automation rule state endpoint uses correct payload format for Jira Cloud ([#110](https://github.com/open-cli-collective/atlassian-cli/pull/110))
- `automation create` strips server-assigned fields and parses `ruleUuid` correctly ([#109](https://github.com/open-cli-collective/atlassian-cli/pull/109))
- `--field` flag handles structured fields (e.g., `priority=High`) in create and update ([#107](https://github.com/open-cli-collective/atlassian-cli/pull/107))
- Validate file input before making network calls ([#86](https://github.com/open-cli-collective/atlassian-cli/pull/86))
- Automation API parsing aligned with Jira Cloud response format ([#87](https://github.com/open-cli-collective/atlassian-cli/pull/87))
- Show user display name instead of account ID in assign command output ([#33](https://github.com/open-cli-collective/jira-ticket-cli/pull/33))
- Convert number and textarea fields to correct API format when updating issues ([#32](https://github.com/open-cli-collective/jira-ticket-cli/pull/32))
