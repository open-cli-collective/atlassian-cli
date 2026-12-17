# Changelog

## [Unreleased]

### Fixed

- `page view` and the `page edit` editor print an ADF page (one with no storage body) as markdown that `page edit` writes back as the same page. A link around inline code lost its link, inline code in bold text split the bold run, bold or italic text running across a link or ending in a space came out unparseable, a second paragraph, code block or quote in a list item left the item, a list nested in a numbered list left it, and code holding backticks broke its fence. Text such as `*`, `_x_`, `[a](b)` or a leading `#` or `1.` printed unescaped and came back as formatting. Mentions, status lozenges, emoji and dates now print as their text and smart links as autolinks, where they were dropped; empty paragraphs no longer print as blank lines. Panels and macros print as before.
- `page edit` and `page create` no longer drop text in angle brackets. `<x>` and `List<String>` lost their bracketed part and a paragraph holding only `<ticket-key>` disappeared, because markdown reads them as HTML tags and the converter dropped HTML; a page read as markdown from ADF and written back lost them too. HTML is now kept as the text it was written as, since ADF cannot render it. This is a visible change: real HTML tags such as `<span>`, `<br>` and `<!-- … -->` now show as text instead of being dropped. `--legacy` storage writes are unchanged.
- `page delete`, `attachment delete`, `space delete` and `config clear` now fail with a `--force` hint when stdin is not a terminal. They used to wait on an open pipe, or read end-of-input as "no", print a cancel message and exit 0, so a script or agent read the cancelled command as a success.
- A fenced code block indented inside a list item or a blockquote is now left as written by `[[wiki link]]` and bracket-macro conversion, as a fence at the start of a line already was. Its wiki links used to become markdown links and its macros placeholder text such as `CFADFM0ENDA`.
- A failed `attachment download` or `page export` no longer prints the signed media URL it was redirected to. An error shows a URL without its query and userinfo.
- `page edit` and `page create` no longer put the ADF `code` mark next to bold, italic or strikethrough, which ADF forbids; inline code inside them keeps only a link. `--legacy` storage writes are unchanged.
- `page edit` and `page create` no longer store markdown escapes and entities as literal text. Reading a page as markdown and writing it back used to add visible backslashes and `&gt;` to its text.
- `page edit` and `page create` no longer run together lines joined by a single newline; the lines are separated by a space, as markdown renders them. A hard line break after inline code is no longer dropped. `--legacy` storage writes are unchanged.
- `attachment list --unused` now reads ADF pages whose storage body is empty, matches attachment references structurally (storage `ri:attachment` elements and ADF media nodes) instead of by filename substring, and pages through all attachments until `--limit` unused results are found ([#456](https://github.com/open-cli-collective/atlassian-cli/issues/456))
- `page view` and `page edit` now fall back to ADF format when the Confluence API returns empty storage content for cloud editor pages ([#150](https://github.com/open-cli-collective/atlassian-cli/issues/150))

### Added

- `page export` command to export a page as a PDF, waiting on the server-side render and writing the result to a file ([#481](https://github.com/open-cli-collective/atlassian-cli/pull/481))
- `page edit --message`/`-m` sets the page version comment, which was always "Updated via cfl". Omitting the flag keeps that default; an empty value sends no comment. Thanks to @dmoruzzi for the feature. ([#473](https://github.com/open-cli-collective/atlassian-cli/pull/473))
- Service account support with bearer auth (`--auth-method bearer`) for scoped API tokens ([#171](https://github.com/open-cli-collective/atlassian-cli/pull/171))
- Wiki-link syntax `[[Page Title]]` and `[[SPACE:Page Title]]` for internal Confluence page links ([#129](https://github.com/open-cli-collective/atlassian-cli/pull/129))
- `space view`, `space create`, `space update`, `space delete` commands for full space management ([#151](https://github.com/open-cli-collective/atlassian-cli/issues/151))
- ADF-to-Markdown converter (`pkg/md.FromADF`) for rendering Atlassian Document Format pages as markdown ([#150](https://github.com/open-cli-collective/atlassian-cli/issues/150))
- Bracket macros (`[TOC]`, `[INFO]...[/INFO]`, etc.) are now converted to proper ADF nodes in the default (cloud editor) upload path ([#137](https://github.com/open-cli-collective/atlassian-cli/pull/137), closes [#133](https://github.com/open-cli-collective/atlassian-cli/issues/133))
- `config show`, `config test`, `config clear` commands ([#47](https://github.com/open-cli-collective/atlassian-cli/pull/47))
- Space key display in page view and search results ([#46](https://github.com/open-cli-collective/atlassian-cli/pull/46))
- Pagination cursor support for space list ([#45](https://github.com/open-cli-collective/atlassian-cli/pull/45))

### Changed

- Search is global unless `--space` is explicit, raw CQL conflicts are rejected, attachment/search limits must be positive, and `page view --full` now emits its documented metadata ([#455](https://github.com/open-cli-collective/atlassian-cli/issues/455))
- `page view`, `page create`, and `page edit` now use `--body-format markdown|adf|xhtml`; removed `--raw`, `--storage`, and `--no-markdown`, made editor buffers representation-safe, and made Markdown conversion fail closed ([#455](https://github.com/open-cli-collective/atlassian-cli/issues/455))
- Improved init and config test UX with user details display ([#56](https://github.com/open-cli-collective/atlassian-cli/pull/56))

## [0.9.0](https://github.com/open-cli-collective/confluence-cli/compare/v0.8.1...v0.9.0) (2026-01-16)


### Features

* add --content-only flag to page view for roundtrip editing ([#66](https://github.com/open-cli-collective/confluence-cli/issues/66)) ([eccc13e](https://github.com/open-cli-collective/confluence-cli/commit/eccc13eff78f711d601d0898cb022dc0cc4d1b84))

## [0.8.1](https://github.com/open-cli-collective/confluence-cli/compare/v0.8.0...v0.8.1) (2026-01-16)


### Bug Fixes

* allow --parent flag to move page without content ([#64](https://github.com/open-cli-collective/confluence-cli/issues/64)) ([863c29d](https://github.com/open-cli-collective/confluence-cli/commit/863c29d869b24a8a194fccc2f4401eedcdbc35ad)), closes [#60](https://github.com/open-cli-collective/confluence-cli/issues/60)
* correct homebrew tap reference ([#63](https://github.com/open-cli-collective/confluence-cli/issues/63)) ([949c85e](https://github.com/open-cli-collective/confluence-cli/commit/949c85e982c34bd1b89565c0def544121c0bda58))
* validate empty content client-side before API call ([#61](https://github.com/open-cli-collective/confluence-cli/issues/61)) ([f122c95](https://github.com/open-cli-collective/confluence-cli/commit/f122c95c928b57458362f3547a1ca94cdcbe92bb)), closes [#59](https://github.com/open-cli-collective/confluence-cli/issues/59)

## [0.8.0](https://github.com/rianjs/confluence-cli/compare/v0.7.0...v0.8.0) (2026-01-15)


### Features

* Support common Confluence macros (TOC, panels, expand) ([#52](https://github.com/rianjs/confluence-cli/issues/52)) ([e991f9f](https://github.com/rianjs/confluence-cli/commit/e991f9f873212bf7c11bc60674df0c51dfa7f6c0))

## [0.7.0](https://github.com/rianjs/confluence-cli/compare/v0.6.0...v0.7.0) (2026-01-14)


### Features

* add --parent flag to page edit command ([#48](https://github.com/rianjs/confluence-cli/issues/48)) ([a66160d](https://github.com/rianjs/confluence-cli/commit/a66160d4c7d38e333f33d8a1e89cc5692b43c046))

## [0.6.0](https://github.com/rianjs/confluence-cli/compare/v0.5.0...v0.6.0) (2026-01-14)


### Features

* add shell completion support ([#44](https://github.com/rianjs/confluence-cli/issues/44)) ([10dbc24](https://github.com/rianjs/confluence-cli/commit/10dbc245b8f09c347c567ca29687b074dbf80ec0)), closes [#43](https://github.com/rianjs/confluence-cli/issues/43)

## [0.5.0](https://github.com/rianjs/confluence-cli/compare/v0.4.0...v0.5.0) (2026-01-13)


### Features

* add cloud editor (ADF) support for page creation ([#40](https://github.com/rianjs/confluence-cli/issues/40)) ([ae8eb8b](https://github.com/rianjs/confluence-cli/commit/ae8eb8b1aa5654ea7cf1085b4bd5229698f75ebf))

## [0.4.0](https://github.com/rianjs/confluence-cli/compare/v0.3.2...v0.4.0) (2026-01-12)


### Features

* add Confluence search with CQL support ([#37](https://github.com/rianjs/confluence-cli/issues/37)) ([bda490c](https://github.com/rianjs/confluence-cli/commit/bda490c9287698fa71ca13a0f6d5789607557526)), closes [#36](https://github.com/rianjs/confluence-cli/issues/36)

## [0.3.2](https://github.com/rianjs/confluence-cli/compare/v0.3.1...v0.3.2) (2026-01-12)


### Bug Fixes

* enable GFM table extension in markdown converter ([#34](https://github.com/rianjs/confluence-cli/issues/34)) ([a21ca4f](https://github.com/rianjs/confluence-cli/commit/a21ca4f15a3c6ccc1d9de89c8ccc1c00a49027a8)), closes [#30](https://github.com/rianjs/confluence-cli/issues/30)

## [0.3.1](https://github.com/rianjs/confluence-cli/compare/v0.3.0...v0.3.1) (2026-01-12)


### Bug Fixes

* add _meta field to JSON list output for pagination ([#32](https://github.com/rianjs/confluence-cli/issues/32)) ([0005918](https://github.com/rianjs/confluence-cli/commit/0005918a8b59abaec41099a1c410017d6a78849a))

## [0.3.0](https://github.com/rianjs/confluence-cli/compare/v0.2.5...v0.3.0) (2026-01-11)


### Features

* add --unused flag to find orphaned attachments ([#28](https://github.com/rianjs/confluence-cli/issues/28)) ([c7653e5](https://github.com/rianjs/confluence-cli/commit/c7653e510951226a851bb4ff4944b50aec814413))

## [0.2.5](https://github.com/rianjs/confluence-cli/compare/v0.2.4...v0.2.5) (2026-01-11)


### Bug Fixes

* preserve tables in HTML to markdown conversion ([#26](https://github.com/rianjs/confluence-cli/issues/26)) ([56340da](https://github.com/rianjs/confluence-cli/commit/56340da499dd0e73cdba6cd4b71ba32e5860d989))

## [0.2.4](https://github.com/rianjs/confluence-cli/compare/v0.2.3...v0.2.4) (2026-01-11)


### Bug Fixes

* preserve code blocks from Confluence UI pages in markdown output ([#24](https://github.com/rianjs/confluence-cli/issues/24)) ([b29653b](https://github.com/rianjs/confluence-cli/commit/b29653bfb37f201181cdb01ca12044719bdfc5f0)), closes [#15](https://github.com/rianjs/confluence-cli/issues/15)

## [0.2.3](https://github.com/rianjs/confluence-cli/compare/v0.2.2...v0.2.3) (2026-01-11)


### Bug Fixes

* reject invalid --status values with helpful error message ([#22](https://github.com/rianjs/confluence-cli/issues/22)) ([ee58d7f](https://github.com/rianjs/confluence-cli/commit/ee58d7f9a8b708ae9a63c48261e2604c540cefd9))

## [0.2.2](https://github.com/rianjs/confluence-cli/compare/v0.2.1...v0.2.2) (2026-01-11)


### Bug Fixes

* resolve space key from spaceId for page copy ([4b85f2a](https://github.com/rianjs/confluence-cli/commit/4b85f2ab51d9ae7486905e12c701943b5c5c92c1))

## [0.2.1](https://github.com/rianjs/confluence-cli/compare/v0.2.0...v0.2.1) (2026-01-11)


### Bug Fixes

* use downloadLink from attachment metadata for downloads ([1621fd8](https://github.com/rianjs/confluence-cli/commit/1621fd885ae451dc2ea8c80f533a3b9c1cd62ee4))
* use downloadLink from attachment metadata for downloads ([42e3053](https://github.com/rianjs/confluence-cli/commit/42e3053e942ff7e131f6f4aade4bab4906e56d42))
* use RELEASE_PAT to trigger release workflow ([3a9fd3c](https://github.com/rianjs/confluence-cli/commit/3a9fd3c5791bb2d21a4c75d747f7d8c4d39172ab))

## [0.2.0](https://github.com/rianjs/confluence-cli/compare/v0.1.1...v0.2.0) (2026-01-10)


### Features

* add attachment delete command ([a9f3d25](https://github.com/rianjs/confluence-cli/commit/a9f3d259281ece084a574855ab1fa9a37d102443))
* add automated releases via release-please ([91d7354](https://github.com/rianjs/confluence-cli/commit/91d7354b59beb7648fe3a30aafc089c00f75622d))
* add automated releases via release-please ([f2d6212](https://github.com/rianjs/confluence-cli/commit/f2d62122120e3c3d282a1ed1d89f39d39c0f1dc6))
* add page copy command ([f86c9ee](https://github.com/rianjs/confluence-cli/commit/f86c9ee72e5b890f2f35ca96854b4cca19e4b43e))
* add page copy command ([7290a3e](https://github.com/rianjs/confluence-cli/commit/7290a3e431cef15da84bfe5b73764dab58c99936))
* warn before overwriting existing files in attachment download ([32a5445](https://github.com/rianjs/confluence-cli/commit/32a5445b8da4691ce77f14beca214dfb9f126cb9))


### Bug Fixes

* pin golangci-lint to v2 in CI ([6bb768e](https://github.com/rianjs/confluence-cli/commit/6bb768e439d9c3250521f4ca8809613fa4f861ed))
* resolve 6 bugs found during chaos testing ([ddc6f77](https://github.com/rianjs/confluence-cli/commit/ddc6f7749c231080dd0c2285829c42bec009c58b))
* resolve golangci-lint v2 issues ([fd699f7](https://github.com/rianjs/confluence-cli/commit/fd699f7617ff2ec2b0174452135211db30dc87d0))
* resolve golangci-lint v2 issues ([2762523](https://github.com/rianjs/confluence-cli/commit/2762523e348626e6cafbfc98f9b2692a50c903d1))
* sanitize attachment download filenames to prevent path traversal ([8f35b16](https://github.com/rianjs/confluence-cli/commit/8f35b16e3f85b02ae16dc467102624b316ba33fd))
