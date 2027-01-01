# Changelog

## Unreleased

### Fixed

- Treat smart quotes as string delimiters only at the start of a key or value,
  keeping apostrophes inside unquoted text such as `Don’t`.
- Keep Markdown code fences inside strings and the values that follow them
  when the JSON needs repair.
- Keep curly quotes and full-width punctuation in quoted strings, such as in
  `{"text": "他说“你好”，然后走了。",}`, instead of ending the string at the
  first curly quote and replacing `，` with `,`.
- Keep all letters of non-ASCII keys and values without quotes or in curly
  quotes, such as `{اسم: 1}`, and read no-break spaces between members as spaces.
- End an array item without quotes at the comma or bracket after it, such as in
  `{"tags": [red, green], "b": 1}`, instead of adding the rest of the document.
- Keep keys and values without quotes that start with a digit, such as in
  `{1: 'a', 2: 'b'}` and `{"w": 10px}`.
- Repair a missing comma between a string value and the next member, instead of
  adding that member to the string.
- Keep the precision of decimals and large integers, read exponents such as
  `1e+3`, and keep text such as `2024-01-02` as a string instead of `0`, when
  the input needs repair.
- End a string at its closing quote when a key without quotes or a trailing comma
  follows, instead of adding the quote to the value.
- Keep braces, and commas followed by a word and a colon, in strings that have a
  closing quote, such as `"Hello {name}, welcome"`, instead of ending the string
  there.

## v0.0.20

### Fixed

- Keep empty strings that end a parenthesised tuple, and empty strings nested
  in parentheses inside arrays, when the input needs repair.
- Keep `null` and empty strings in arrays, and the items after them, when the
  input needs repair.
- Keep valid JSON unchanged when a string holds a code fence or full-width
  punctuation.
- Decode `\uXXXX` and `\f` escapes, and escapes at the start of a string, when
  the input needs repair.

## v0.0.18

### Added

- Add a library options/result API for parsed values, reader/file input, strict
  repair, repair logs, and stream-stable partial JSON.
- Add standard and salvage schema-guided repair for headless callers, including
  scalar coercion, defaults, required properties, nested containers, schema
  constraints, and local references.

### Fixed

- Recognize Python-style `None` as JSON `null`.
- Require literal boundaries before converting `True`, `False`, and `Null`, so
  values such as `TrueBlue` remain strings.

## v0.0.17

- Fix lint: remove unused `isSmartQuote`, fix ineffectual assignment.
- Upgrade CI: goreleaser v2, actions v6, Go 1.23.

## v0.0.16

### New Features

- Smart/curly quote support: `\u201c`, `\u201d`, `\u201e`, `\u2018`, `\u2019`, `\uff02`, `\uff07` (Chinese LLM full-width quotes).
- Full-width punctuation normalization: `｛｝［］：，；` → ASCII equivalents.
- Code fence handling: `` ```json ... ``` `` blocks stripped and parsed.
- Comment stripping: `//`, `/* */`, `#` comments removed from input.
- Multiple top-level JSON values collected into an array.
- Duplicate key deduplication: non-comma-separated duplicates split into separate objects.
- Code fence within string values: `` ```json ... ``` `` inside strings parsed as JSON.

### Bug Fixes

- Fixed infinite recursion on Unicode number bytes (issue #23).
- Fixed `stripComments` breaking strings with unescaped quotes (Issue #18 regression).
- Fixed `normalizePunctuation` corrupting invalid UTF-8 bytes.
- Fixed smart quote parsing skipping characters with double index increment.

### Improvements

- Ported upstream Python `json_repair` v0.61.0 features to Go.
- 80 test cases (up from 66), all passing.

## v0.0.15

- Fix version synchronization between CLI and Git tag using ldflags.

## v0.0.8

- More test cases.
- Sync upstream.

## v0.0.7

- Enhance README
- Add golangci-lint

## v0.0.6

- Use bytes.IndexByte instead of Contains
- fix upstream #29
- Split MustRepairJSON

## v0.0.5

### Improvements

- Tuning goreleaser, remove draft
- UT action
- Change minimal Go version

## v0.0.4

### New Features

- Add Homebrew tap.

## v0.0.3

### New Features

- Introduced `jsonrepair` as a command-line interface for easier use.

### Improvements

- Initialized `goreleaser` to streamline the release process.

### Bug Fixes

- Resolved an issue reported in upstream repository (#26).

## v0.0.2

### New Features

- Implemented `markerRecord` to enhance the tracking of nested data structures.

### Bug Fixes

- Addressed a bug identified in the upstream repository (#24).

### Deprecations

- (This section is left empty as there are no items to be removed in this release.)

## v0.0.1

### Initial Release

- Launched the initial version of `json-repair`, a tool designed to fix malformed JSON files.

### Deprecations

- (This section is left empty as there are no items to be removed in this initial release.)
