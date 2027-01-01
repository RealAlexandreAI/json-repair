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
    JSON Repair：修复 LLM 输出的异常 JSON。
    <br />
    <a href="README.md">English</a>
    ·
    <a href="https://goplay.tools/snippet/zyLfsLcsTwg">在线 Playground</a>
    ·
    <a href="https://github.com/RealAlexandreAI/json-repair/issues/new?labels=bug&template=bug-report---.md">报告 Bug</a>
    ·
    <a href="https://github.com/RealAlexandreAI/json-repair/issues/new?labels=enhancement&template=feature-request---.md">请求新功能</a>
  </p>
</div>


<!-- ABOUT THE PROJECT -->

## 🔧 Repair JSON！修复 LLM 输出的异常 JSON

欢迎使用 json-repair。它是一个 Go 库，附带一个小 CLI，用来修复会打断大语言模型（LLM）流程的 JSON 异常。
它是 [json_repair](https://github.com/mangiucugna/json_repair) 的 Go 移植，基于 Go 1.27，零外部依赖。
最新版本：[v0.0.20](https://github.com/RealAlexandreAI/json-repair/releases/tag/v0.0.20)。

### 🎯 为什么选择 JSON Repair？

- 🏎️ GO 兼容性：纯 Go 库（`github.com/RealAlexandreAI/json-repair`），API 紧凑，简单调用和高级修复都能覆盖。
- 🔗 零依赖：没有第三方模块，只有一份很小的 `go.mod`。
- 📚 测试充分：覆盖面完整的测试集，把每条修复路径的行为都固定下来。
- 🤖 自动检测与修复：从语法到结构，识别并纠正大量 JSON 错误。
- 📐 库与终端 CLI：`RepairJSON` 返回紧凑字符串；`RepairWithOptions` 提供解析后的值、日志、严格模式、流式未完成 JSON 和按 schema 修复；CLI 可以接在命令管道里使用。
- 🧩 感知 schema：标准模式和 salvage 模式由 JSON Schema 对象或布尔 schema 引导。
- ⚙️ 不用为错误焦虑：`RepairJSON` 总会返回修复后的字符串；信任环境下可以用 `MustRepairJSON`。

### 🔍 能修哪些坏掉的 LLM JSON

- 单引号 `{'key': 'value'}`
- 换行 `\n`
- 格式不正确的 JSON 字符串 `{"key": TRUE, "key2": FALSE, "key3": Null`
- 混合引号的字符串 `{'key': 'string', 'key2': false, "key3": null, "key4": unquoted}`
- 未闭合数组 `[1, 2, 3, 4`
- 未闭合数组对象 `{"employees":["John", "Anna",`
- 单独的左括号 `[`
- 单独的右括号 `]`
- 多余换行的数组 `[[1\n\n]`
- 错误的键值对 `{foo: [}`
- 正确的 JSON 字符串 `{"text": "The quick brown fox won't jump"}`
- 错误的键值对 `{"value_1": "value_2": "data"}`
- 带注释的 JSON 字符串 `{"value_1": true, COMMENT "value_2": "data"}`
- 带前导空格的 JSON 字符串 `- { "test_key": ["test_value", "test_value2"] }`
- 含链接的字符串 `{ "content": "[LINK]("https://google.com")" }`
- 未闭合链接字符串 `{ "content": "[LINK](" }`
- 未闭合链接并多出一个键 `{ "content": "[LINK](", "key": true }`
- 错误的键值对 `{"key":"",}`
- Python 字面量 `{"none": None, "prefix": TrueBlue, "valid": True}`（`None` 变成 `null`，`TrueBlue` 保持字符串）
- 全角标点 `｛＂key＂：＂value＂｝` 和智能引号 `{“key”: “value”}` → `{"key":"value"}`
- 多个顶层值 `{"key":"value"}[1,2,3,true]` → `[{"key":"value"},[1,2,3,true]]`
- 括号元组 `(1, 2, True)` → `[1,2,true]`
- 数组里的 `null` 和空字符串 `{"scores":[1,null,3],"b":2,}` → `{"b":2,"scores":[1,null,3]}`
- 元组末尾的空字符串 `(1, null, "")` → `[1,null,""]`
- 需要修复的 `\uXXXX` 和 `\f` 转义 `{"city":"Z\u00fcrich",}` → `{"city":"Zürich"}`
- 等等。

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- HOW A CALL RUNS -->

## 🧭 一次调用怎么走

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

`normalize` 去掉 ` ```json ` 代码围栏、`//`、`/* */` 和 `#` 注释，并把字符串之外的全角括号、冒号、逗号、分号换成 ASCII。引号变体由解析器识别，不做整段替换。已经合法的 JSON 只做紧凑化后原样返回；只有输入不是合法 JSON，或设置了 `SkipJSONValidation` 时，才会走解析器。

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- GETTING STARTED -->

## 🏁 安装

把 JSON Repair 加到你的 Go 项目：

```shell
go get github.com/RealAlexandreAI/json-repair
```

CLI 来自本仓库的 Homebrew formula：

```shell
brew install RealAlexandreAI/json-repair/jsonrepair
```

也可以从 [Releases](https://github.com/RealAlexandreAI/json-repair/releases) 下载发布包。GoReleaser 为 linux、darwin、windows 构建 `jsonrepair`（`CGO_ENABLED=0`）。二进制名是 `jsonrepair`。

<!-- USAGE EXAMPLES -->

## 用法

```go
package main

import (
    "github.com/RealAlexandreAI/json-repair"
)

func main() {
    // LLM 输出的坏 JSON
    in := "```json {'employees':['John', 'Anna', ```"

    out, err := jsonrepair.RepairJSON(in)
    // out: {"employees":["John","Anna"]}
    _, _ = out, err

    // 修复失败时 MustRepairJSON 返回 ""。
    _ = jsonrepair.MustRepairJSON(in)
}
```

> 另有一个 `MustRepairJSON`，适合不适合做错误处理的场景，例如管道和信任环境。

更多用例在 [`jsonrepair_test.go`](jsonrepair_test.go) 和下面的
[能修什么](#能修什么) 表里。对象键的输出顺序跟随 Go `encoding/json` 的 map 编码，跨键不稳定。

<p align="right">(<a href="#readme-top">back to top</a>)</p>

## 库 API

`RepairJSON` 和 `MustRepairJSON` 保持原有的紧凑字符串行为。
需要解析后的值或高级修复行为的无头调用方可以用库选项 API：

```go
input := `{"key": }`
result, err := jsonrepair.RepairWithOptions(input, jsonrepair.RepairOptions{
    Logging: true,
})

result.Value // 解析后的 Go 值
result.JSON  // 紧凑的修复结果
result.Log   // Logging 为 true 时的修复动作
```

`RepairOptions` 的零值就是普通修复路径。它还支持
`Strict`、`StreamStable`、`SkipJSONValidation`、`Logging` 和按 schema 修复。
只需要解析后的 Go 值时用短接口 `RepairValue`。无头场景的流和文件输入由
`RepairReader` 和 `RepairFile` 覆盖。

### 函数

| 函数 | 签名 | 返回 |
| --- | --- | --- |
| `RepairJSON` | `(src string) (string, error)` | 紧凑的修复结果。 |
| `MustRepairJSON` | `(src string) string` | 同样的 JSON；出错时返回 `""`。 |
| `RepairValue` | `(src string) (any, error)` | 只返回解析后的 Go 值。 |
| `RepairWithOptions` | `(src string, options RepairOptions) (RepairResult, error)` | `Value`、紧凑 `JSON`、`Log`。 |
| `RepairReader` | `(reader io.Reader, options RepairOptions) (RepairResult, error)` | 读完整个 reader 再修复。 |
| `RepairFile` | `(filename string, options RepairOptions) (RepairResult, error)` | 读文件。不写回磁盘。 |
| `RepairJSONWithSchema` | `(src string, schema map[string]any) (string, error)` | 标准模式的 schema 修复。 |
| `NewJSONParser` | `(in string) *JSONParser` | 默认选项的解析器。 |

`RepairResult` 字段：`Value any`、`JSON string`、`Log []RepairLogEntry`。每条日志有 `Text` 和 `Context`。只有 `Logging` 为 true 时 `Log` 才非 nil；输入已是合法 JSON 时，它是空的非 nil 切片。

修复过程中的 panic 会被恢复，并作为 `repair json panic: ...` 返回。`Schema` 和 `Strict` 不能同时使用。`SchemaRepairMode` 为 `"salvage"` 但没有 schema 时返回错误。

### RepairOptions

| 字段 | 类型 | 作用 |
| --- | --- | --- |
| `SkipJSONValidation` | `bool` | 跳过合法 JSON 快路径，始终走解析器。 |
| `Logging` | `bool` | 填充 `RepairResult.Log`。 |
| `StreamStable` | `bool` | 把未写完的字符串闭合，而不是让默认解析器重新解释尾部。 |
| `Strict` | `bool` | 拒绝重复键、缺少 `:`、空键或空值，以及多个顶层值。 |
| `Schema` | `any` | JSON Schema 对象（`map[string]any`）或布尔 schema。 |
| `SchemaRepairMode` | `SchemaRepairMode` | `""` 和 `"standard"` 是标准模式。`"salvage"` 丢弃不合法的数组元素，并可以找回符合 schema 的顶层片段。 |

### 按 schema 修复

按 schema 修复支持 object、array、标量，以及 `required`、`default`、`enum`、`const`、`items`、`additionalItems`、`patternProperties`、`additionalProperties`、`anyOf`、`oneOf`、`allOf` 和本地 `$ref`（只支持 `#/...`）。schema 类型是 object 或 array 的字符串会再按嵌套 JSON 解析一次。salvage 模式可以丢掉不符合元素 schema 的数组项；标准模式返回这个错误。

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

Python 的 Pydantic 模型和 `json.dumps` 关键字参数不属于这个 API。字符串里的 Unicode 会保留。

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- WHAT IT REPAIRS -->

## 🧰 能修什么

下表是当前测试里 `RepairJSON` 的紧凑 JSON。解析器重建对象时，键序可能和输入不同；
表里写的是修复结果本身。

| 输入 | 输出 |
| --- | --- |
| `{'key': 'string', 'key2': false, "key3": null, "key4": unquoted}` | `{"key":"string","key2":false,"key3":null,"key4":"unquoted"}` |
| `{"key": TRUE, "key2": FALSE, "key3": Null` | `{"key":true,"key2":false,"key3":null}` |
| `{"none": None, "prefix": TrueBlue, "valid": True}` | `None` 变成 `null`，`True` 变成 `true`，`TrueBlue` 仍是字符串 |
| `[1, 2, 3, 4` | `[1,2,3,4]` |
| `{"employees":["John", "Anna",` | `{"employees":["John","Anna"]}` |
| `[` | `[]` |
| `]` | `""` |
| `[[1` 加空行再加 `]` | `[[1]]` |
| `{foo: [}` | `{"foo":[]}` |
| `{"value_1": true, COMMENT "value_2": "data"}` | `{"value_1":true,"value_2":"data"}` |
| ` - { "test_key": ["test_value", "test_value2"] }` | 含该数组的对象 |
| `{ "content": "[LINK]("https://google.com")" }` | 链接文本保留，内部引号转义 |
| `{"key":"",}` | `{"key":""}` |
| `` ```json { ... } ``` `` | 去掉围栏，修复对象 |
| `(1, 2, True)` | `[1,2,true]` |
| `(1, null, "")` | `[1,null,""]` |
| `{"key":"value"}[1,2,3,true]` | `[{...},[1,2,3,true]]` |
| `{"city":"Z\u00fcrich",}` | `{"city":"Zürich"}` |
| `{“key”: “value”}` 和 `｛＂key＂：＂value＂｝` | `{"key":"value"}` |

另外覆盖：未闭合字符串、缺逗号、前后多余的非 JSON 文本、井号注释和块注释、重复键，以及包在 JSON 外面的代码围栏。其余部分已经合法的 JSON 里，用逗号分隔的重复键会原样留在紧凑字符串中；`RepairResult.Value` 保留后写的值。输入不是合法 JSON，或设置了 `SkipJSONValidation` 时走解析器，逗号分隔的重复键会被覆盖，只输出一个键。重复键和前一个值之间没有逗号时，不会拆成第二个对象：`{"a":1 "a":2}` 变成 `[{"a":1},"a",2]`。

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- TERMINAL CLI -->

## Terminal CLI

```bash

# 从原始字符串
jsonrepair -i "{'employees':['John', 'Anna', "
# output: {"employees":["John","Anna"]}

# 从文件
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

`-i` 和 `-f` 同时给出且 `-i` 非空时，用 `-i`。读文件和修复失败时，错误写入 stderr，退出码非零。没有 `-i` 也没有 `-f` 时不打印内容。`-v` 打印 `Version: ` 加 ldflags 注入的版本；未注入时是 `Version: dev`。没有 stdin 管道模式。

_也可以从 Releases 下载二进制，见
[Releases](https://github.com/RealAlexandreAI/json-repair/releases)。_

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- ROADMAP -->

## Roadmap

- [x] 从 Python 项目移植
- [x] 最低 Go 版本
- [x] 覆盖测试用例
- [x] 终端 CLI 支持
- [x] Workflow 与 GitHub Action
- [x] Homebrew tap
- [x] 支持全角字符检测
- [x] 智能/弯引号支持
- [x] 多个顶层 JSON 值
- [x] 重复键去重
- [x] 库选项 API：解析值、日志、reader/file 输入、严格模式、流式未完成 JSON
- [x] 按 schema 修复：标准模式与 salvage 模式
- [x] 带字面量边界的 Python 字面量 `None`、`True`、`False`、`Null`
- [x] 修复时解码 `\uXXXX` 和 `\f` 转义
- [x] 保留数组与元组里的 `null` 和空字符串元素

完整的功能提议与已知问题见 [open issues](https://github.com/RealAlexandreAI/json-repair/issues)。

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- CONTRIBUTING -->

## Contributing

开源社区的贡献让学习、启发和创造变得更有意义，任何贡献都 **非常受欢迎**。

如果有改进建议，欢迎 fork 仓库并提交 pull request，也可以直接开一个标签为 "enhancement" 的 issue。
别忘了给项目点个 star，再次感谢！

1. Fork 项目
2. 创建功能分支（`git checkout -b feature/AmazingFeature`）
3. 提交改动（`git commit -m 'Add some AmazingFeature'`）
4. 推送分支（`git push origin feature/AmazingFeature`）
5. 打开 Pull Request

<p align="right">(<a href="#readme-top">back to top</a>)</p>

## 相关项目

- [python json_repair](https://github.com/mangiucugna/json_repair) - json-repair 的灵感来源。

<!-- LICENSE -->

## 许可证

基于 GPLv3 许可证发布，详见 `LICENSE`。

<p align="right">(<a href="#readme-top">back to top</a>)</p>


<!-- CONTACT -->

## 联系

RealAlexandreAI - [@RealAlexandreAI](https://twitter.com/RealAlexandreAI)

项目链接：[https://github.com/RealAlexandreAI/json-repair](https://github.com/RealAlexandreAI/json-repair)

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
