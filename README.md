<!-- Improved compatibility of back to top link: See: https://github.com/RealAlexandreAI/json-repair/pull/73 -->
<a name="readme-top"></a>
<!--
*** Thanks for checking out the Best-README-Template. If you have a suggestion
*** that would make this better, please fork the repo and create a pull request
*** or simply open an issue with the tag "enhancement".
*** Don't forget to give the project a star!
*** Thanks again! Now go create something AMAZING! :D
-->



<!-- PROJECT SHIELDS -->
<!--
*** I'm using markdown "reference style" links for readability.
*** Reference links are enclosed in brackets [ ] instead of parentheses ( ).
*** See the bottom of this document for the declaration of the reference variables
*** for contributors-url, forks-url, etc. This is an optional, concise syntax you may use.
*** https://www.markdownguide.org/basic-syntax/#reference-style-links
-->
[![Contributors][contributors-shield]][contributors-url]
[![Forks][forks-shield]][forks-url]
[![Stargazers][stars-shield]][stars-url]
[![Issues][issues-shield]][issues-url]
[![GPL License][license-shield]][license-url]


<!-- PROJECT LOGO -->
<br />
<div align="center">
  <a href="https://github.com/RealAlexandreAI/json-repair">
    <img src="images/logo.png" alt="Logo" width="80" height="80">
  </a>

<h3 align="center">json-repair</h3>

  <p align="center">
    JSON Repair: Solution for JSON Anomalies from LLMs.
    <br />
    <a href="README.zh.md">中文文档</a>
    ·
    <a href="https://goplay.tools/snippet/zyLfsLcsTwg">Online Playground</a>
    ·
    <a href="https://github.com/RealAlexandreAI/json-repair/issues/new?labels=bug&template=bug-report---.md">Report Bug</a>
    ·
    <a href="https://github.com/RealAlexandreAI/json-repair/issues/new?labels=enhancement&template=feature-request---.md">Request Feature</a>
  </p>
</div>


<!-- ABOUT THE PROJECT -->

## 🔧 Repair JSON! Solution for JSON Anomalies from LLMs

Welcome to json-repair, your go-to solution for fixing the JSON anomalies that can sidetrack your Large
Language Model (LLM) processes. It is a Go library and a small CLI, a Go port of
[json_repair](https://github.com/mangiucugna/json_repair), built on Go 1.27 with zero external dependencies.
Latest release: [v0.0.20](https://github.com/RealAlexandreAI/json-repair/releases/tag/v0.0.20).

### 🎯 Why Choose JSON Repair?

- 🏎️ GO Compatibility: a plain Go library (`github.com/RealAlexandreAI/json-repair`) with a compact API for quick calls and for advanced repair.
- 🔗 Zero Dependencies: no third-party modules, one small `go.mod`.
- 📚 Rich Test Cases: a comprehensive suite that pins the behavior of every repair path.
- 🤖 Auto-Detection & Repair: identifies and corrects a wide range of JSON errors, from syntax to structural issues.
- 📐 Library & Terminal CLI: `RepairJSON` for the compact string, `RepairWithOptions` for parsed values, logs, strict mode, stream-stable partial JSON and schema-guided repair, and a CLI that can be chained with command pipes.
- 🧩 Schema-Aware: standard and salvage modes guided by JSON Schema objects or boolean schemas.
- ⚙️ No Anxiety About Error: `RepairJSON` returns a repaired string, `MustRepairJSON` is there for trusted environments.

### 🔍 Supported Broken LLM JSON Output

- Single quotes `{'key': 'value'}`
- Line feed `\n`
- Improperly formatted JSON string `{"key": TRUE, "key2": FALSE, "key3": Null`
- String with mixed quotes `{'key': 'string', 'key2': false, "key3": null, "key4": unquoted}`
- Unclosed array `[1, 2, 3, 4`
- Unclosed array object `{"employees":["John", "Anna",`
- Standalone left bracket `[`
- Standalone right bracket `]`
- Array with extra line breaks `[[1\n\n]`
- Incorrect key-value pair `{foo: [}`
- Correct JSON string `{"text": "The quick brown fox won't jump"}`
- Incorrect key-value pair `{"value_1": "value_2": "data"}`
- JSON string with comment `{"value_1": true, COMMENT "value_2": "data"}`
- JSON string with leading spaces `- { "test_key": ["test_value", "test_value2"] }`
- String containing a link `{ "content": "[LINK]("https://google.com")" }`
- Unclosed link string `{ "content": "[LINK](" }`
- Unclosed link and extra key string `{ "content": "[LINK](", "key": true }`
- Incorrect key-value pair `{"key":"",}`
- Python literals `{"none": None, "prefix": TrueBlue, "valid": True}` (`None` becomes `null`, `TrueBlue` stays a string)
- Full-width punctuation `｛＂key＂：＂value＂｝` and smart quotes `{“key”: “value”}` → `{"key":"value"}`
- Multiple top-level values `{"key":"value"}[1,2,3,true]` → `[{"key":"value"},[1,2,3,true]]`
- Parenthesised tuples `(1, 2, True)` → `[1,2,true]`
- `null` and empty string items in arrays `{"scores":[1,null,3],"b":2,}` → `{"b":2,"scores":[1,null,3]}`
- Empty strings that end a tuple `(1, null, "")` → `[1,null,""]`
- `\uXXXX` and `\f` escapes that need repair `{"city":"Z\u00fcrich",}` → `{"city":"Zürich"}`
- etc.

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- HOW A CALL RUNS -->

## 🧭 How a Call Runs

```mermaid
flowchart LR
  in[LLM text] --> norm[normalize]
  norm --> valid{valid JSON?}
  valid -->|yes| compact[compact]
  valid -->|no| parse[repair parser]
  compact --> schema{schema set?}
  parse --> schema
  schema -->|no| out[compact JSON]
  schema -->|yes| guide[standard or salvage]
  guide --> out
```

`normalize` strips ` ```json ` fences, `//`, `/* */`, and `#` comments, and maps full-width brackets, colons, commas, and semicolons outside of strings to ASCII. Quote variants are recognized by the parser, not rewritten in a blanket pass. Already-valid JSON is compacted and returned unchanged; the parser runs only when the input is not valid JSON, or when `SkipJSONValidation` is set.

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- GETTING STARTED -->

## 🏁 Getting Started

To add JSON Repair to your Go project, use the following command:

```shell
go get github.com/RealAlexandreAI/json-repair
```

CLI, from this repository's Homebrew formula:

```shell
brew install RealAlexandreAI/json-repair/jsonrepair
```

Or download a release archive from [Releases](https://github.com/RealAlexandreAI/json-repair/releases). GoReleaser builds `jsonrepair` for linux, darwin, and windows (`CGO_ENABLED=0`). The binary name is `jsonrepair`.

<!-- USAGE EXAMPLES -->

## Usage

```go
package main

import (
    "github.com/RealAlexandreAI/json-repair"
)

func main() {
    // broken JSON string from LLM
    in := "```json {'employees':['John', 'Anna', ```"

    out, err := jsonrepair.RepairJSON(in)
    // out: {"employees":["John","Anna"]}
    _, _ = out, err

    // MustRepairJSON returns "" when repair fails.
    _ = jsonrepair.MustRepairJSON(in)
}
```

> Additionally, there is `MustRepairJSON` for scenarios that are not suitable for error handling, such as pipes and
> trusted environments.

More cases are in [`jsonrepair_test.go`](jsonrepair_test.go) and the table under
[What it repairs](#what-it-repairs). Object key order in the output follows Go's `encoding/json` map encoding,
so it is not stable across keys.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

## Library API

`RepairJSON` and `MustRepairJSON` keep their existing compact-string behavior.
Headless callers that need the parsed value or advanced repair behavior can use
the library options API:

```go
input := `{"key": }`
result, err := jsonrepair.RepairWithOptions(input, jsonrepair.RepairOptions{
    Logging: true,
})

result.Value // parsed Go value
result.JSON  // compact repaired JSON
result.Log   // repair actions when Logging is true
```

The zero value of `RepairOptions` is the normal repair path. It also supports
`Strict`, `StreamStable`, `SkipJSONValidation`, `Logging`, and schema-guided
repair. `RepairValue` is the short form when only the parsed Go value is
needed. `RepairReader` and `RepairFile` cover headless stream and file input.

### Functions

| Function | Signature | Returns |
| --- | --- | --- |
| `RepairJSON` | `(src string) (string, error)` | Compact repaired JSON. |
| `MustRepairJSON` | `(src string) string` | Same JSON, or `""` on error. |
| `RepairValue` | `(src string) (any, error)` | Parsed Go value only. |
| `RepairWithOptions` | `(src string, options RepairOptions) (RepairResult, error)` | `Value`, compact `JSON`, and `Log`. |
| `RepairReader` | `(reader io.Reader, options RepairOptions) (RepairResult, error)` | Reads the whole reader, then repairs. |
| `RepairFile` | `(filename string, options RepairOptions) (RepairResult, error)` | Reads the file. Does not write it back. |
| `RepairJSONWithSchema` | `(src string, schema map[string]any) (string, error)` | Schema repair in standard mode. |
| `NewJSONParser` | `(in string) *JSONParser` | Parser with default options. |

`RepairResult` fields: `Value any`, `JSON string`, `Log []RepairLogEntry`. Each log entry has `Text` and `Context`. `Log` is nil unless `Logging` is true; for valid JSON it is an empty non-nil slice.

A panic inside repair is recovered and returned as `repair json panic: ...`. `Schema` and `Strict` together return an error. `SchemaRepairMode` `"salvage"` without a schema returns an error.

### RepairOptions

| Field | Type | Effect |
| --- | --- | --- |
| `SkipJSONValidation` | `bool` | Skip the valid-JSON fast path and always run the parser. |
| `Logging` | `bool` | Fill `RepairResult.Log`. |
| `StreamStable` | `bool` | Keep an unfinished string closed, instead of letting the default parser reinterpret the tail. |
| `Strict` | `bool` | Reject duplicate keys, a missing `:`, an empty key or value, and more than one top-level value. |
| `Schema` | `any` | JSON Schema object (`map[string]any`) or a boolean schema. |
| `SchemaRepairMode` | `SchemaRepairMode` | `""` and `"standard"` are standard. `"salvage"` drops invalid array items and can recover a schema-matching top-level fragment. |

### Schema-guided repair

Schema-guided repair accepts object, array, and scalar schemas, plus `required`, `default`, `enum`, `const`, `items`, `additionalItems`, `patternProperties`, `additionalProperties`, `anyOf`, `oneOf`, `allOf`, and local `$ref` (`#/...` only). A string whose schema type is object or array is parsed again as nested JSON. Salvage mode can drop an array item that fails the item schema; standard mode returns that error.

```go
schema := map[string]any{
    "type": "array",
    "items": map[string]any{"type": "integer"},
}
out, err := jsonrepair.RepairWithOptions(`[1,"bad",2]`, jsonrepair.RepairOptions{
    Schema:           schema,
    SchemaRepairMode: jsonrepair.SchemaRepairSalvage,
})
// out.JSON: [1,2]
_, _ = out, err
```

Python Pydantic models and Python `json.dumps` keyword arguments are not part of this API. Unicode in string values is preserved.

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- WHAT IT REPAIRS -->

## 🧰 What It Repairs

Outputs below are the compact JSON from `RepairJSON` on the current tests. Where the parser rebuilds an object,
key order can differ from the input; the table shows the logical repair.

| Input | Output |
| --- | --- |
| `{'key': 'string', 'key2': false, "key3": null, "key4": unquoted}` | `{"key":"string","key2":false,"key3":null,"key4":"unquoted"}` |
| `{"key": TRUE, "key2": FALSE, "key3": Null` | `{"key":true,"key2":false,"key3":null}` |
| `{"none": None, "prefix": TrueBlue, "valid": True}` | `None` becomes `null`, `True` becomes `true`, `TrueBlue` stays a string |
| `[1, 2, 3, 4` | `[1,2,3,4]` |
| `{"employees":["John", "Anna",` | `{"employees":["John","Anna"]}` |
| `[` | `[]` |
| `]` | `""` |
| `[[1` plus a blank line plus `]` | `[[1]]` |
| `{foo: [}` | `{"foo":[]}` |
| `{"value_1": true, COMMENT "value_2": "data"}` | `{"value_1":true,"value_2":"data"}` |
| ` - { "test_key": ["test_value", "test_value2"] }` | object with that array |
| `{ "content": "[LINK]("https://google.com")" }` | link text kept, inner quotes escaped |
| `{"key":"",}` | `{"key":""}` |
| `` ```json { ... } ``` `` | fence removed, object repaired |
| `(1, 2, True)` | `[1,2,true]` |
| `(1, null, "")` | `[1,null,""]` |
| `{"key":"value"}[1,2,3,true]` | `[{...},[1,2,3,true]]` |
| `{"city":"Z\u00fcrich",}` | `{"city":"Zürich"}` |
| `{“key”: “value”}` and `｛＂key＂：＂value＂｝` | `{"key":"value"}` |

Also covered: unclosed strings, missing commas, leading or trailing non-JSON text, hash and block comments, duplicate keys, and a code fence wrapped around the JSON. Comma-separated duplicate keys in otherwise valid JSON are left in the compact string; `RepairResult.Value` keeps the later value. The parser itself, used when the input is not valid JSON or `SkipJSONValidation` is set, overwrites a comma-separated duplicate and emits one key. A duplicate key with no comma between it and the previous value is not split into a second object: `{"a":1 "a":2}` becomes `[{"a":1},"a",2]`.

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- TERMINAL CLI -->

## Terminal CLI

```bash

# from raw string
jsonrepair -i "{'employees':['John', 'Anna', "
# output: {"employees":["John","Anna"]}

# from file
jsonrepair -f <json-file>.json
```

```text
Usage: jsonrepair <options>
Options:
	-f 	 File path (Default )
	-h 	 Print help (Default false)
	-i 	 String input inline (Default )
	-v 	 Print version details (Default false)
```

`-i` wins over `-f` when both are set and `-i` is non-empty. File and repair errors go to stderr and return a nonzero exit status. With no `-i` and no `-f`, the command prints nothing. `-v` prints `Version: ` plus the ldflags value, or `Version: dev` when unset. There is no stdin pipe mode.

_You can also download a binary from Releases, please refer to
the [Releases](https://github.com/RealAlexandreAI/json-repair/releases)._

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- ROADMAP -->

## Roadmap

- [x] Convert project from Python
- [x] Minimum Go version
- [x] Cover test cases
- [x] Terminal CLI support
- [x] Workflow and GitHub Action
- [x] Add Homebrew tap
- [x] Support Full-width character detection
- [x] Smart/curly quote support
- [x] Multiple top-level JSON values
- [x] Duplicate key deduplication
- [x] Library options API: parsed values, logs, reader/file input, strict mode, stream-stable partial JSON
- [x] Schema-guided repair: standard and salvage modes
- [x] Python literals `None`, `True`, `False`, `Null` with literal boundaries
- [x] Decode `\uXXXX` and `\f` escapes during repair
- [x] Keep `null` and empty string items in arrays and tuples

See the [open issues](https://github.com/RealAlexandreAI/json-repair/issues) for a full list of proposed features (and
known issues).

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- CONTRIBUTING -->

## Contributing

Contributions are what make the open source community such an amazing place to learn, inspire, and create. Any
contributions you make are **greatly appreciated**.

If you have a suggestion that would make this better, please fork the repo and create a pull request. You can also
simply open an issue with the tag "enhancement".
Don't forget to give the project a star! Thanks again!

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

<p align="right">(<a href="#readme-top">back to top</a>)</p>

## Related Project

- [python json_repair](https://github.com/mangiucugna/json_repair) - Inspiration of json-repair.

<!-- LICENSE -->

## License

Distributed under the GPLv3 License. See `LICENSE` for more information.

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- CONTACT -->

## Contact

RealAlexandreAI - [@RealAlexandreAI](https://twitter.com/RealAlexandreAI)

Project Link: [https://github.com/RealAlexandreAI/json-repair](https://github.com/RealAlexandreAI/json-repair)

<p align="right">(<a href="#readme-top">back to top</a>)</p>

## Sponsor


<!-- MARKDOWN LINKS & IMAGES -->
<!-- https://www.markdownguide.org/basic-syntax/#reference-style-links -->

[contributors-shield]: https://img.shields.io/github/contributors/RealAlexandreAI/json-repair.svg?style=for-the-badge

[contributors-url]: https://github.com/RealAlexandreAI/json-repair/graphs/contributors

[forks-shield]: https://img.shields.io/github/forks/RealAlexandreAI/json-repair.svg?style=for-the-badge

[forks-url]: https://github.com/RealAlexandreAI/json-repair/network/members

[stars-shield]: https://img.shields.io/github/stars/RealAlexandreAI/json-repair.svg?style=for-the-badge

[stars-url]: https://github.com/RealAlexandreAI/json-repair/stargazers

[issues-shield]: https://img.shields.io/github/issues/RealAlexandreAI/json-repair.svg?style=for-the-badge

[issues-url]: https://github.com/RealAlexandreAI/json-repair/issues

[license-shield]: https://img.shields.io/github/license/RealAlexandreAI/json-repair.svg?style=for-the-badge

[license-url]: https://github.com/RealAlexandreAI/json-repair/blob/main/LICENSE
