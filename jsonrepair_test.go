package jsonrepair

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"
)

// Test_RepairJSON
//
//	Description:
//	param t
func Test_RepairJSON(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{
			in: `
				{
					"name": "John",
					"age": 30,
					"isMarried": false
				}`,
			want: `{"name":"John","age":30,"isMarried":false}`,
		},
		{
			in: "```json\n" +
				"{\n" +
				"	\"name\": \"John\",\n" +
				"	\"age\": 30,\n" +
				"	\"isMarried\": false\n" +
				"}\n" +
				"```",
			want: `{"age":30,"isMarried":false,"name":"John"}`,
		},
		{
			in:   "[]",
			want: `[]`,
		},
		{
			in:   "   {  }   ",
			want: `{}`,
		},
		{
			in:   `"`,
			want: `""`,
		},
		{
			in:   "\n",
			want: `""`,
		},
		{
			in:   `  {"key": true, "key2": false, "key3": null}`,
			want: `{"key":true,"key2":false,"key3":null}`,
		},
		{
			in:   "{\"key\": TRUE, \"key2\": FALSE, \"key3\": Null } ",
			want: `{"key":true,"key2":false,"key3":null}`,
		},
		{
			in:   "{\"key\": TRUE, \"key2\": FALSE, \"key3\": Null  ",
			want: `{"key":true,"key2":false,"key3":null}`,
		},
		{
			in:   "{'key': 'string', 'key2': false, \"key3\": null, \"key4\": unquoted}",
			want: `{"key":"string","key2":false,"key3":null,"key4":"unquoted"}`,
		},
		{
			in:   `{"name": "John", "age": 30, "city": "New York"}`,
			want: `{"name":"John","age":30,"city":"New York"}`,
		},
		{
			in:   "[1, 2, 3, 4]",
			want: `[1,2,3,4]`,
		},
		{
			in:   "[1, 2, 3, 4",
			want: `[1,2,3,4]`,
		},
		{
			in:   `{"employees":["John", "Anna", "Peter"]} `,
			want: `{"employees":["John","Anna","Peter"]}`,
		},

		{
			in:   `{"name": "John", "age": 30, "city": "New York`,
			want: `{"age":30,"city":"New York","name":"John"}`,
		},
		{
			in:   `{"name": "John", "age": 30, city: "New York"}`,
			want: `{"age":30,"city":"New York","name":"John"}`,
		},
		{
			in:   `{"name": "John", "age": 30, "city": New York}`,
			want: `{"age":30,"city":"New York","name":"John"}`,
		},
		{
			in:   `{"name": John, "age": 30, "city": "New York"}`,
			want: `{"age":30,"city":"New York","name":"John"}`,
		},
		{
			in:   `[1, 2, 3,`,
			want: `[1,2,3]`,
		},
		{
			in:   `{"employees":["John", "Anna",`,
			want: `{"employees":["John","Anna"]}`,
		},

		{
			in:   " ",
			want: `""`,
		},
		{
			in:   "[",
			want: "[]",
		},
		{
			in:   "]",
			want: `""`,
		},
		{
			in:   "[[1\n\n]",
			want: "[[1]]",
		},
		{
			in:   "{",
			want: "{}",
		},
		{
			in:   "}",
			want: `""`,
		},
		{
			in:   `{"`,
			want: `{}`,
		},
		{
			in:   `["`,
			want: `[]`,
		},
		{
			in:   `'\"'`,
			want: `""`,
		},
		{
			in:   "string",
			want: `""`,
		},
		{
			in:   `{foo: [}`,
			want: `{"foo":[]}`,
		},
		{
			in:   `{"key": "value:value"}`,
			want: `{"key":"value:value"}`,
		},
		// TODO Full-width character support
		//{
		//	in:       `{“slanted_delimiter”: "value"}`,
		//	want: `{"slanted_delimiter": "value"}`,
		//},

		{
			in:   `{"name": "John", "age": 30, "city": "New`,
			want: `{"age":30,"city":"New","name":"John"}`,
		},
		{
			in:   `{"employees":["John", "Anna", "Peter`,
			want: `{"employees":["John","Anna","Peter"]}`,
		},
		{
			in:   `{"employees":["John", "Anna", "Peter"]}`,
			want: `{"employees":["John","Anna","Peter"]}`,
		},
		{
			in:   `{"text": "The quick brown fox,"}`,
			want: `{"text":"The quick brown fox,"}`,
		},
		{
			in:   `{"text": "The quick brown fox won\'t jump"}`,
			want: `{"text":"The quick brown fox won't jump"}`,
		},

		{
			in:   `{"value_1": "value_2": "data"}`,
			want: `{"value_1":"value_2\": \"data"}`,
		},
		{
			in:   `{"value_1": true, COMMENT "value_2": "data"}`,
			want: `{"value_1":true,"value_2":"data"}`,
		},
		{
			in:   `{"value_1": true, SHOULD_NOT_EXIST "value_2": "data" AAAA }`,
			want: `{"value_1":true,"value_2":"data"}`,
		},
		{
			in:   `{"": true, "key2": "value2"}`,
			want: `{"":true,"key2":"value2"}`,
		},
		{
			in:   ` - { "test_key": ["test_value", "test_value2"] }`,
			want: `{"test_key":["test_value","test_value2"]}`,
		},
		{
			in:   `{ "content": "[LINK]("https://google.com")" }`,
			want: `{"content":"[LINK](\"https://google.com\")"}`,
		},
		{
			in:   `{ "content": "[LINK](" }`,
			want: `{"content":"[LINK]("}`,
		},
		{
			in:   `{ "content": "[LINK](", "key": true }`,
			want: `{"content":"[LINK](","key":true}`,
		},
		{
			in: "```json\n" +
				"{\n" +
				"	\"key\": \"value\"\n" +
				"}\n" +
				"```",
			want: `{"key":"value"}`,
		},
		{
			in:   "````{ \"key\": \"value\" }```",
			want: `{"key": "value"}`,
		},
		{
			in:   `{"real_content": "Some string: Some other string Some string <a href=\"https://domain.com\">Some  link</a>"}`,
			want: `{"real_content":"Some string: Some other string Some string <a href=\"https://domain.com\">Some  link</a>"}`,
		},
		{
			in:   "{\"key\\_1\n\": \"value\"}",
			want: `{"key_1":"value"}`,
		},
		{
			in:   "{\"key\t\\_\": \"value\"}",
			want: `{"key\t_": "value"}`,
		},
		{
			in:   `{""answer"":[{""traits"":''Female aged 60+'',""answer1"":""5""}]}`,
			want: `{"answer":[{"traits":"Female aged 60+","answer1":"5"}]}`,
		},
		{
			in:   `{ "words": abcdef", "numbers": 12345", "words2": ghijkl" }`,
			want: `{"words":"abcdef","numbers":12345,"words2":"ghijkl"}`,
		},
		{
			in: `
				{
				  "resourceType": "Bundle",
				  "id": "1",
				  "type": "collection",
				  "entry": [
					{
					  "resource": {
						"resourceType": "Patient",
						"id": "1",
						"name": [
						  {"use": "official", "family": "Corwin", "given": ["Keisha", "Sunny"], "prefix": ["Mrs."},
						  {"use": "maiden", "family": "Goodwin", "given": ["Keisha", "Sunny"], "prefix": ["Mrs."]}
						]
					  }
					}
				  ]
				}
				`,
			want: `{"resourceType": "Bundle", "id": "1", "type": "collection", "entry": [{"resource": {"resourceType": "Patient", "id": "1", "name": [{"use": "official", "family": "Corwin", "given": ["Keisha", "Sunny"], "prefix": ["Mrs."]}, {"use": "maiden", "family": "Goodwin", "given": ["Keisha", "Sunny"], "prefix": ["Mrs."]}]}}]}`,
		},
		{
			in:   `{"html": "<h3 id="aaa">Waarom meer dan 200 Technical Experts - "Passie voor techniek"?</h3>"}`,
			want: `{"html":"<h3 id=\"aaa\">Waarom meer dan 200 Technical Experts - \"Passie voor techniek\"?</h3>"}`,
		},
		{
			in:   `{"key": .25}`,
			want: `{"key": 0.25}`,
		},

		{
			in:   `{  'reviews': [    {      'version': 'new',      'line': 1,      'severity': 'Minor',      'issue_type': 'Standard practice suggestion',      'issue': 'The merge request description is missing a link to the original issue or bug report.',      'suggestions': 'Add a link to the original issue or bug report in the *Issue* section.'    },    {      'version': 'new',      'line': 2,      'severity': 'Minor',      'issue_type': 'Standard practice suggestion',      'issue': 'The merge request description is missing a description of the critical issue or bug being addressed.',      'suggestions': 'Add a description of the critical issue or bug being addressed in the *Problem* section.'    } ]`,
			want: `{"reviews":[{"issue":"The merge request description is missing a link to the original issue or bug report.","issue_type":"Standard practice suggestion","line":1,"severity":"Minor","suggestions":"Add a link to the original issue or bug report in the *Issue* section.","version":"new"},{"issue":"The merge request description is missing a description of the critical issue or bug being addressed.","issue_type":"Standard practice suggestion","line":2,"severity":"Minor","suggestions":"Add a description of the critical issue or bug being addressed in the *Problem* section.","version":"new"}]}`,
		},
		{
			in:   `{"key":"",}`,
			want: `{"key":""}`,
		},
		{
			in:   `{"none": None, "prefix": TrueBlue, "valid": True}`,
			want: `{"none":null,"prefix":"TrueBlue","valid":true}`,
		},
		{
			in:   `(1, 2, True)`,
			want: `[1,2,true]`,
		},
		{
			in:   `{"value": (1)}`,
			want: `{"value":1}`,
		},
		{
			in:   "```json{\"array_key\": [{\"item_key\": 1\n}], \"outer_key\": 2}```",
			want: `{"array_key": [{"item_key": 1}], "outer_key": 2}`,
		},

		{
			in: `[
	{"Master""господин"}
	]`,
			want: `[{"Master":"господин"}]`,
		},
		// Issue #19: Stack overflow with trailing invalid characters
		{
			in: `
    {
      "Be": "",
      "gone": ""
    }
    ",п"г`,
			want: `{"Be":"","gone":""}`,
		},
		// Issue #18: Unescaped quotes inside string values
		{
			in:   `{"name": "John is "good",hah", "age": 30}`,
			want: `{"name":"John is \"good\",hah","age":30}`,
		},
		// Missing comma after a string value
		{
			in:   `{"a": "hi" "b": "x, y" "c": "z"}`,
			want: `{"a":"hi","b":"x, y","c":"z"}`,
		},
		{
			in:   `[{"a": {"b": "x" "c": "y"} "d": 1}, {'a': 'x' 'b': 'y'}]`,
			want: `[{"a":{"b":"x","c":"y"},"d":1},{"a":"x","b":"y"}]`,
		},
		{
			in:   `{"a": "say "no" "maybe": q", "b": 1}`,
			want: `{"a":"say \"no\" \"maybe\": q","b":1}`,
		},
		// PR #21: Extra '}' instead of ']' should not lose fields after array
		{
			in:   `{"items":[{"query":"smart phone","category":["smartphone"],"boost":{"tags":["flagship","5G","high-performance"],"ageGroup":"young_adult","gender":"male","brand":["Apple","Samsung","Google"],"price":{"min":800,"max":1500}},"filter":{"tags":["premium"],"gender":"male","brand":["Apple","Samsung","Google"],"price":{"min":800}}}}],"size":50}`,
			want: `{"items":[{"boost":{"ageGroup":"young_adult","brand":["Apple","Samsung","Google"],"gender":"male","price":{"max":1500,"min":800},"tags":["flagship","5G","high-performance"]},"category":["smartphone"],"filter":{"brand":["Apple","Samsung","Google"],"gender":"male","price":{"min":800},"tags":["premium"]},"query":"smart phone"}],"size":50}`,
		},
		// Issue #23: Unicode number bytes (0xB2-0xB6 etc.) must not cause infinite recursion
		{
			in:   "[\xb3]",
			want: `[]`,
		},
		{
			in:   "{\"a\":\xb2}",
			want: `{"a":""}`,
		},
		{
			in:   "[\xb9]",
			want: `[]`,
		},
		{
			in:   "[\xbc]",
			want: `[]`,
		},
		// Smart/curly double quotes
		{
			in:   "{\u201ckey\u201d: \u201cvalue\u201d}",
			want: `{"key":"value"}`,
		},
		// Smart/curly single quotes
		{
			in:   "{\u2018key\u2019: \u2018value\u2019}",
			want: `{"key":"value"}`,
		},
		// Full-width quotes
		{
			in:   "{\uff02key\uff02: \uff02value\uff02}",
			want: `{"key":"value"}`,
		},
		// Mixed ASCII and curly quotes
		{
			in:   "{\u201ckey\": \"value\u201d}",
			want: `{"key":"value"}`,
		},
		// German low-9 quotes
		{
			in:   "{\u201ekey\u201c: \u201cvalue\u201d}",
			want: `{"key":"value"}`,
		},
		// Chinese LLM output with full-width punctuation
		{
			in:   "\uff5b\uff02key\uff02\uff1a\uff02value\uff02\uff5d",
			want: `{"key":"value"}`,
		},
		// Smart quotes in array
		{
			in:   "[\u201citem1\u201d, \u201citem2\u201d]",
			want: `["item1","item2"]`,
		},
		{in: `{"a":1} 7 true null "" -2.5`, want: `[{"a":1},7,true,null,"",-2.5]`},
		// Upstream: multiple JSON values (test_multiple_jsons)
		{
			in:   `[]`,
			want: `[]`,
		},
		{
			in:   `{"key":"value"}[1,2,3,true]`,
			want: `[{"key":"value"},[1,2,3,true]]`,
		},
		// Upstream: mixed quotes (test_missing_and_mixed_quotes)
		{
			in:   `{"key": ""value"}`,
			want: `{"key":"value"}`,
		},
		{
			in:   `{"key": value , }`,
			want: `{"key":"value"}`,
		},
		// Upstream: code fence in string (test_string_json_llm_block)
		{
			in:   "```json{\"key\": [\"item1\", \"item2\"]}```",
			want: `{"key":["item1","item2"]}`,
		},
		// Upstream: leading/trailing characters (test_leading_trailing_characters)
		{
			in:   "````{ \"key\": \"value\" }```",
			want: `{"key":"value"}`,
		},
		// Upstream: duplicate keys in object
		{
			in:   `{"key":"value","key":"value2"}`,
			want: `{"key":"value2"}`,
		},
	}

	caseNo := 1
	for _, tt := range tests {
		t.Run("CASE-"+strconv.Itoa(caseNo), func(t *testing.T) {
			t.Log(tt.in)
			got1, err := RepairJSON(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got1, tt.want) {
				t.Errorf("RepairJSON() = %v, want %v, param in is %v", got1, tt.want, tt.in)
			}

			got2 := MustRepairJSON(tt.in)
			if !jsonStringsEqual(got2, tt.want) {
				t.Errorf("RepairJSON() = %v, want %v, param in is %v", got2, tt.want, tt.in)
			}
		})
		caseNo++
	}
}

func TestRepairJSONCodeFencesInStrings(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"array with trailing comma", "[\"```\",1,]", "[\"```\",1]"},
		{"code sample", "{\"answer\":\"Example:\\n```go\\ntext\\n```\\nDone.\",\"ok\":true,}",
			"{\"answer\":\"Example:\\n```go\\ntext\\n```\\nDone.\",\"ok\":true}"},
		{"embedded JSON sample", "{\"answer\":\"```json\\n{\\\"a\\\":1}\\n```\",\"ok\":true,}",
			"{\"answer\":\"```json\\n{\\\"a\\\":1}\\n```\",\"ok\":true}"},
		{"curly quotes", "{“example”:“```js\\nabc\\n```”, “done”:1,}",
			"{\"done\":1,\"example\":\"```js\\nabc\\n```\"}"},
		{"missing outer closing fence", "```json\n{\"md\":\"Use ``` fences\",\"page\":3}",
			"{\"md\":\"Use ``` fences\",\"page\":3}"},
		{"unfinished string in fenced block", "```json\n{\"example\":\"Hello\n```", `{"example":"Hello"}`},
		{"single quotes and comment", "['```go\\n// sample\\n```', /* comment */ 2]", "[\"```go\\n// sample\\n```\",2]"},
		{"text after closing fence", "```json\n{\n \"status\": \"ok\"\n}\n```\nSee [1,2]", `{"status":"ok"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RepairJSON(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got, tc.want) {
				t.Errorf("RepairJSON() = %s, want %s", got, tc.want)
			}
		})
	}
}

// The trailing commas make the input invalid, so the parser has to read the arrays.
func TestRepairJSONKeepsEmptyArrayItems(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"null", `{"scores":[1,null,3],"b":2,}`, `{"scores":[1,null,3],"b":2}`},
		{"python none", `["a", None, 'b']`, `["a",null,"b"]`},
		{"empty string", `{"row":["x","","y"],"b":1,}`, `{"row":["x","","y"],"b":1}`},
		{"repeated empty strings", `{"row":["","",""],"b":"",}`, `{"row":["","",""],"b":""}`},
		{"single quotes", `['','a',]`, `["","a"]`},
		{"nested", `[[null],[""],]`, `[[null],[""]]`},
		{"spaces only", "{\"a\":[\n ],\"b\":1,}", `{"a":[],"b":1}`},
		{"cut off after a quote", `["a","`, `["a"]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RepairJSON(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got, tt.want) {
				t.Errorf("RepairJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

// A parenthesised tuple must not swallow its closing parenthesis into a
// trailing empty string, and an empty string nested in parentheses must
// survive inside an array.
func TestRepairJSONKeepsEmptyStringBeforeParen(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"single value", `(1, "")`, `[1,""]`},
		{"after null", `(1, null, "")`, `[1,null,""]`},
		{"only value", `("")`, `""`},
		{"with content", `("a", "")`, `["a",""]`},
		{"single quotes", `(1, '')`, `[1,""]`},
		{"whitespace", "(1, \"\" )", `[1,""]`},
		{"nested tuple", `(1, (2, ""))`, `[1,[2,""]]`},
		{"object value", `{"a": (1, "")}`, `{"a":[1,""]}`},
		{"array item", "[1, (\"\")]", `[1,""]`},
		{"array trailing", `[(""), 1]`, `["",1]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RepairJSON(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got, tt.want) {
				t.Errorf("RepairJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Valid JSON must keep its string content, even if it looks like something to repair.
func TestRepairJSONKeepsValidJSON(t *testing.T) {
	for _, in := range []string{
		"{\"answer\":\"Run:\\n```sh\\nls\\n```\\nDone.\",\"ok\":true}",
		"[\"```\",1]",
		"{\"text\":\"你好，世界：｛a｝\"}",
	} {
		got, err := RepairJSON(in)
		if err != nil {
			t.Fatal(err)
		}
		if got != in {
			t.Errorf("RepairJSON() = %v, want %v", got, in)
		}
	}
}

// The trailing commas make the input invalid, so the parser has to decode the strings.
func TestRepairJSONDecodesEscapes(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"unicode escape", `{"city":"Z\u00fcrich",}`, `{"city":"Zürich"}`},
		{"unicode escapes only", `{"text":"\u4f60\u597d",}`, `{"text":"你好"}`},
		{"surrogate pair", `{"text":"ok \ud83d\ude00!",}`, `{"text":"ok 😀!"}`},
		{"lone surrogate", `{"text":"a\ud83d\u4f60",}`, `{"text":"a�你"}`},
		{"escaped quote", `{"text":"say \u0022hi\u0022, ok",}`, `{"text":"say \"hi\", ok"}`},
		{"unicode escape in key", `{"\u00fcber":1,}`, `{"über":1}`},
		{"form feed", `{"text":"a\fb",}`, `{"text":"a\fb"}`},
		{"newline at start", `{"text":"\nhi",}`, `{"text":"\nhi"}`},
		{"quote at start", `{"text":"\"hi\" she said",}`, `{"text":"\"hi\" she said"}`},
		{"backslash at start", `{"text":"\\new",}`, `{"text":"\\new"}`},
		{"incomplete unicode escape", `{"text":"a\u12",}`, `{"text":"au12"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RepairJSON(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got, tt.want) {
				t.Errorf("RepairJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Keys and values without ASCII quotes must keep every byte of their characters.
func TestRepairJSONKeepsNonASCIICharacters(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"arabic keys", `{اسم: "علي"}`, `{"اسم":"علي"}`},
		{"arabic key after a number", `{رقم: 1, عمر: 30}`, `{"رقم":1,"عمر":30}`},
		{"hebrew", `{שם: דוד, גיל: 30}`, `{"שם":"דוד","גיל":30}`},
		{"accents", `{à: 1, voilà: 2}`, `{"à":1,"voilà":2}`},
		{"curly quotes", `{“公司”: “阿里”, “内容”: “x”}`, `{"公司":"阿里","内容":"x"}`},
		{"no-break spaces", "{\u00a0a: 1\u00a0,\u00a0\"b\": 2}", `{"a":1,"b":2}`},
		{"comma and colon in the text", `{"a":"مرحبا, اسم: علي","b":1,}`, `{"a":"مرحبا, اسم: علي","b":1}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RepairJSON(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got, tt.want) {
				t.Errorf("RepairJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Curly quotes and full-width punctuation in a quoted string are text. The
// input needs repair for another reason.
func TestRepairJSONKeepsPunctuationInStrings(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"full-width punctuation", `{"text": "你好，世界：［1］｛a｝；", "ok": True}`, `{"text":"你好，世界：［1］｛a｝；","ok":true}`},
		{"curly quotes", `{"text": "他说“你好”，然后走了。", "ok": true,}`, `{"text":"他说“你好”，然后走了。","ok":true}`},
		{"curly quotes in english", `{"text": "She said “hello” to me", "ok": True}`, `{"text":"She said “hello” to me","ok":true}`},
		{"only a quotation", `["“a”，“b”", "”",]`, `["“a”，“b”","”"]`},
		{"curly apostrophe", `{'text': 'It’s fine', 'ok': 1}`, `{"text":"It’s fine","ok":1}`},
		{"braces after a quotation", `{"text": "“{name}”, {x}", "ok": 1,}`, `{"text":"“{name}”, {x}","ok":1}`},
		{"keys", `{"甲，乙": 1, "“丙”": 2,}`, `{"甲，乙":1,"“丙”":2}`},
		{"escaped quote", `{"text": "\"甲\"，乙",}`, `{"text":"\"甲\"，乙"}`},
		{"cut off", `{"text": "他说“你好”，然后`, `{"text":"他说“你好”，然后"}`},
		{"curly quotes as delimiters", `{“text”： “你好，世界”， “b”： 2}`, `{"text":"你好，世界","b":2}`},
		{"full-width structure", `｛"a"： "甲，乙"， "b"： ［1， "丙：丁"］｝`, `{"a":"甲，乙","b":[1,"丙：丁"]}`},
		{"mixed quotes", `{"a”： "甲”， "b"： “乙"}`, `{"a":"甲","b":"乙"}`},
		{"missing quote before a comma", `{"a"： "甲， "b"： 1}`, `{"a":"甲","b":1}`},
		{"missing quote before a brace", `｛"a"： "甲｝`, `{"a":"甲"}`},
		{"missing opening quote", `［甲"］`, `["甲"]`},
		{"apostrophe before the document", `Here's the JSON： ｛'a'： '甲，乙'｝`, `{"a":"甲，乙"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RepairJSON(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got, tt.want) {
				t.Errorf("RepairJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

// The trailing commas make the input invalid, so the parser has to read the numbers.
func TestRepairJSONKeepsNumbers(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{`{"price":19.99,}`, `{"price":19.99}`},
		{`[0.1,16777217.5,-2e-7,]`, `[0.1,16777217.5,-2e-7]`},
		{`{"n":1e+3,}`, `{"n":1000}`},
		{`[1E+3,2,]`, `[1000,2]`},
		{`{"id":12345678901234567890,}`, `{"id":12345678901234567890}`},
		{`{"n":1e400,}`, `{"n":1e400}`},
		{`{"date":2024-01-02,}`, `{"date":"2024-01-02"}`},
		{`["a",1/3,1.5.2,]`, `["a","1/3","1.5.2"]`},
	}
	for _, tt := range tests {
		got, err := RepairJSON(tt.in)
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("RepairJSON(%s) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

// Text without quotes ends at the end of its array item, and can start with a digit, as in the Python original.
func TestRepairJSONKeepsTextWithoutQuotes(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"array", `{"tags": [red, dark green], "b": 1}`, `{"tags":["red","dark green"],"b":1}`},
		{"array on several lines", "{\"tags\": [\n  red,\n  green\n], \"b\": 1}", `{"tags":["red","green"],"b":1}`},
		{"array with other values", `[a, "b", 3, true, [c, d], {e: f}]`, `["a","b",3,true,["c","d"],{"e":"f"}]`},
		{"python dict", `{1: 'a', 2: 'b'}`, `{"1":"a","2":"b"}`},
		{"nested python dicts", `{'a': {1: 2, 3: {4: None}}}`, `{"a":{"1":2,"3":{"4":null}}}`},
		{"number after a quoted key", `{"a": 1, 2: "b"}`, `{"a":1,"2":"b"}`},
		{"decimal and negative keys", `{1.5: 'a', -1: 'b', 1: 'c'}`, `{"1.5":"a","-1":"b","1":"c"}`},
		{"keys with letters", `{1st: "a", 2nd: "b"}`, `{"1st":"a","2nd":"b"}`},
		{"values with a unit", `{"w": 10px, "h": -5px}`, `{"w":"10px","h":"-5px"}`},
		{"values with a unit in an array", `[10px, 20px]`, `["10px","20px"]`},
		{"hexadecimal value", `{"id": 3a7f, "b": 1}`, `{"id":"3a7f","b":1}`},
		{"numbers without spaces", `{a:1,b:2,3:4,5:"1,000"}`, `{"a":1,"b":2,"3":4,"5":"1,000"}`},
		{"time as the last value", `{"t": 10:30}`, `{"t":10}`},
		{"more numbers after the last value", `{"p": {"rgb": 255, 0, 0}, "b": 1}`, `{"p":{"rgb":255},"b":1}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RepairJSON(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got, tt.want) {
				t.Errorf("RepairJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

// The quote before a comma ends the string, even if no quoted key follows.
func TestRepairJSONEndsStringBeforeComma(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"unquoted keys", `{a: "x", b: "y"}`, `{"a":"x","b":"y"}`},
		{"unquoted keys on lines", "{\n  a: \"x\",\n  b : \"y\"\n}", `{"a":"x","b":"y"}`},
		{"single quotes", `{a: 'x', b: 'y'}`, `{"a":"x","b":"y"}`},
		{"key with a dot", `{a: "x", b.c: "y"}`, `{"a":"x","b.c":"y"}`},
		{"non-ASCII keys", `{名前: "x", 住所: "y"}`, `{"名前":"x","住所":"y"}`},
		{"trailing comma in a list", `[{"a":"x",},{"a":"y"}]`, `[{"a":"x"},{"a":"y"}]`},
		{"trailing comma in an object", `{"a":{"b":"x", },"c":"y"}`, `{"a":{"b":"x"},"c":"y"}`},
		{"quotes in the text", `{a: "the "quick", brown" fox", b: "y"}`, `{"a":"the \"quick\", brown\" fox","b":"y"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RepairJSON(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got, tt.want) {
				t.Errorf("RepairJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

// A brace or a comma inside a string with a closing quote is text.
func TestRepairJSONKeepsClosedStrings(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"placeholder", `{"prompt":"Hello {name}, welcome","id":1,}`, `{"prompt":"Hello {name}, welcome","id":1}`},
		{"code", `{'code': 'if (x) { y(); }', 'lang': 'js'}`, `{"code":"if (x) { y(); }","lang":"js"}`},
		{"brace at the end", `{"a":"{x}","b":1,}`, `{"a":"{x}","b":1}`},
		{"object in a list", `{"a":[{"b":"{x} y"}],"c":["z"],}`, `{"a":[{"b":"{x} y"}],"c":["z"]}`},
		{"escaped quote", `{"a":"{x} \"y\" z","b":1,}`, `{"a":"{x} \"y\" z","b":1}`},
		{"curly quotes", `{“a”: “{x} y”, “b”: 1}`, `{"a":"{x} y","b":1}`},
		{"missing comma", `{"a":"{x} y" "b":1}`, `{"a":"{x} y","b":1}`},
		{"missing brace", `{"a":"b {x}"`, `{"a":"b {x}"}`},
		{"comment", "{\"a\":\"{x}\" // note\n}", `{"a":"{x}"}`},
		{"comma and colon", `{"a":"Dear Bob, note: call me","b":1,}`, `{"a":"Dear Bob, note: call me","b":1}`},
		{"no closing quote before a brace", `[{"a":"x}, {"b":"y"}]`, `[{"a":"x"},{"b":"y"}]`},
		{"no closing quote before a comma", `{"a":"x, "b":"y"}`, `{"a":"x","b":"y"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RepairJSON(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got, tt.want) {
				t.Errorf("RepairJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Smart quotes open strings only at the start of a key or value. Inside text
// without quotes they are content and must not hide comments or outer fences.
func TestRepairJSONSmartQuoteDelimiters(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"apostrophe before line comment", "{a: Don’t worry, b: // comment\n 2}", "{\"a\":\"Don’t worry\",\"b\":2}"},
		{"apostrophe in outer code block", "```json\n{a: Don’t worry, b: 1}\n```\nSee [1,2]", "{\"a\":\"Don’t worry\",\"b\":1}"},
		{"apostrophes before block comment", "{a: Don’t and won’t, b: /* comment */ 2}", "{\"a\":\"Don’t and won’t\",\"b\":2}"},
		{"apostrophe before hash comment", "{a: Don’t worry, b: # comment\n 2}", "{\"a\":\"Don’t worry\",\"b\":2}"},
		{"plural possessive", "{a: the users’, b: // comment\n 2}", "{\"a\":\"the users’\",\"b\":2}"},
		{"apostrophe in key", "{user’s: value, b: // comment\n 2}", "{\"user’s\":\"value\",\"b\":2}"},
		{"apostrophe in array", "[Don’t worry, 2, // comment\n 3]", "[\"Don’t worry\",2,3]"},
		{"text starting with digits", "{a: 10px don’t, b: /* comment */ 2}", "{\"a\":\"10px don’t\",\"b\":2}"},
		{"opening single quote inside text", "{a: rock ‘n roll, b: // comment\n 2}", "{\"a\":\"rock ‘n roll\",\"b\":2}"},
		{"full-width apostrophe inside text", "{a: Don＇t worry, b: // comment\n 2}", "{\"a\":\"Don＇t worry\",\"b\":2}"},
		{"apostrophes on several lines", "{a: Don’t\nworry’s, b: // comment\n 2}", "{\"a\":\"Don’t\\nworry’s\",\"b\":2}"},
		{"comment inside unquoted text", "{a: hello /* note ‘ */ don’t, b: // comment\n 2}", "{\"a\":\"hello  don’t\",\"b\":2}"},
		{"quoted string after apostrophe", "```json\n{a: Don’t, b: “Use ``` // keep”, c: # remove\n 3}\n```\nSee [1,2]", "{\"a\":\"Don’t\",\"b\":\"Use ``` // keep\",\"c\":3}"},
		{"stray double quote inside text", "```json\n{a: hello”, b: // comment\n 2}\n```\nSee [1,2]", "{\"a\":\"hello\",\"b\":2}"},
		{"curly delimiters: double", "```json\n{“a”: /* remove */ “// line /* block */ # hash ```”, b: // remove\n 2}\n```\nSee [1,2]", "{\"a\":\"// line /* block */ # hash ```\",\"b\":2}"},
		{"curly delimiters: single", "```json\n{‘a’: /* remove */ ‘// line /* block */ # hash ```’, b: // remove\n 2}\n```\nSee [1,2]", "{\"a\":\"// line /* block */ # hash ```\",\"b\":2}"},
		{"curly delimiters: German", "```json\n{„a“: /* remove */ „// line /* block */ # hash ```“, b: // remove\n 2}\n```\nSee [1,2]", "{\"a\":\"// line /* block */ # hash ```\",\"b\":2}"},
		{"curly delimiters: full-width double", "```json\n{＂a＂: /* remove */ ＂// line /* block */ # hash ```＂, b: // remove\n 2}\n```\nSee [1,2]", "{\"a\":\"// line /* block */ # hash ```\",\"b\":2}"},
		{"curly delimiters: full-width single", "```json\n{＇a＇: /* remove */ ＇// line /* block */ # hash ```＇, b: // remove\n 2}\n```\nSee [1,2]", "{\"a\":\"// line /* block */ # hash ```\",\"b\":2}"},
		{"curly delimiters: reversed single", "```json\n{’a‘: /* remove */ ’// line /* block */ # hash ```‘, b: // remove\n 2}\n```\nSee [1,2]", "{\"a\":\"// line /* block */ # hash ```\",\"b\":2}"},
		{"curly delimiters: reversed double", "```json\n{”a“: /* remove */ ”// line /* block */ # hash ```“, b: // remove\n 2}\n```\nSee [1,2]", "{\"a\":\"// line /* block */ # hash ```\",\"b\":2}"},
		{"opening quotes after comments", "{a: // note ‘\n /* note ’ */ ‘x // keep’, c: // remove\n 2}", "{\"a\":\"x // keep\",\"c\":2}"},
		{"opening quotes in nested arrays", "{a: [‘x // keep’, [“y /* keep */”]],}", "{\"a\":[\"x // keep\",[\"y /* keep */\"]]}"},
		{"opening quotes in parentheses", "(‘x // keep’, “y /* keep */”,)", "[\"x // keep\",\"y /* keep */\"]"},
		{"opening quotes after quoted values without commas", "{\"a\": \"x\" “b”: “y // keep” “c”: 1}", "{\"a\":\"x\",\"b\":\"y // keep\",\"c\":1}"},
		{"opening quotes after containers without commas", "{a: {b: c} “d”: “y // keep”, e: [f] ‘g’: ‘z # keep’}", "{\"a\":{\"b\":\"c\"},\"d\":\"y // keep\",\"e\":[\"f\"],\"g\":\"z # keep\"}"},
		{"quoted key on the next line", "{\na: hello\n“b”: “y # keep”\n}", "{\"a\":\"hello\",\"b\":\"y # keep\"}"},
		{"full-width punctuation", "｛‘a’：‘x // keep’，‘b’：Don’t，c：# remove\n 2｝", "{\"a\":\"x // keep\",\"b\":\"Don’t\",\"c\":2}"},
		{"empty quoted strings", "{a: ‘‘, b: “”, c: // remove\n 2}", "{\"a\":\"\",\"b\":\"\",\"c\":2}"},
		{"mixed delimiters", "{a: \"x // keep”, b: ‘y /* keep', c: // remove\n 3}", "{\"a\":\"x // keep\",\"b\":\"y /* keep\",\"c\":3}"},
		{"unfinished quoted string before final fence", "```json\n{a: Don’t, b: ‘unfinished // keep\n```", "{\"a\":\"Don’t\",\"b\":\"unfinished // keep\"}"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RepairJSON(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonStringsEqual(got, tc.want) {
				t.Errorf("RepairJSON(%q) = %s, want %s", tc.in, got, tc.want)
			}
		})
	}
}

func TestNormalizeInputSmartQuotesAfterUnicodeSpaces(t *testing.T) {
	in := "{a:\u00a0‘x // keep’, b:\u3000“y # keep”, c: // remove\n 2}"
	want := "{a:\u00a0‘x // keep’, b:\u3000“y # keep”, c: \n 2}"
	if got := normalizeInput(in); got != want {
		t.Errorf("normalizeInput(%q) = %q, want %q", in, got, want)
	}
}

// jsonStringsEqual
//
//	Description:
//	param jsonStr1
//	param jsonStr2
//	return bool
func jsonStringsEqual(jsonStr1, jsonStr2 string) bool {
	var jsonObj interface{}
	err := json.Unmarshal([]byte(jsonStr1), &jsonObj)
	if err != nil {
		return false
	}

	var jsonObj2 interface{}
	err = json.Unmarshal([]byte(jsonStr2), &jsonObj2)
	if err != nil {
		return false
	}

	return reflect.DeepEqual(jsonObj, jsonObj2)
}
