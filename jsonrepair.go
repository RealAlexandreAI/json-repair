package jsonrepair

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// RepairJSON
//
//	@Description:
//	@param src
//	@return dst
//	@return err
func RepairJSON(src string) (dst string, err error) {
	result, err := RepairWithOptions(src, RepairOptions{})
	return result.JSON, err
}

// MustRepairJSON
//
//	@Description:
//	@param src
//	@return dst
func MustRepairJSON(src string) (dst string) {
	result, err := RepairWithOptions(src, RepairOptions{})
	if err != nil {
		return ""
	}
	return result.JSON
}

// collectMultipleTopLevel handles multiple sequential JSON values (upstream _parse_top_level).
// If there are remaining elements after the first, they are collected into an array.
func (p *JSONParser) collectMultipleTopLevel(result any) any {
	p.topLevelValues = []any{result}
	if p.index >= len(p.container) {
		return result
	}
	elements := []any{result}
	for p.index < len(p.container) {
		p.skipWhitespaces()
		c, b := p.getByte(0)
		if b && c == ',' {
			p.index++
		}
		p.skipWhitespaces()
		c, b = p.getByte(0)
		if !b {
			break
		}
		if p.strict {
			p.fail("multiple top-level JSON elements found in strict mode")
			break
		}
		if c == '{' || c == '[' {
			elements = append(elements, p.parseJSON())
			continue
		}
		// Decode scalar fragments at their own offset, retaining null, empty strings and number precision.
		if c == '"' || c == '-' || (c >= '0' && c <= '9') || c == 't' || c == 'f' || c == 'n' {
			decoder := json.NewDecoder(strings.NewReader(p.container[p.index:]))
			decoder.UseNumber()
			var value any
			if err := decoder.Decode(&value); err == nil {
				p.index += int(decoder.InputOffset())
				next, more := p.getByte(0)
				if !more || isLiteralBoundary(next) || next == '{' || next == '[' {
					elements = append(elements, value)
				}
				continue
			}
		}
		if c == '\'' {
			elements = append(elements, p.parseString())
		} else {
			p.index++
		}
	}
	p.topLevelValues = elements
	if len(elements) > 1 {
		return elements
	}
	return result
}

// NewJSONParser
//
//	Description:
//	param in
//	return *JSONParser
func NewJSONParser(in string) *JSONParser {
	return newJSONParser(in, parserOptions{})
}

type parserOptions struct {
	logging      bool
	streamStable bool
	strict       bool
}

func newJSONParser(in string, options parserOptions) *JSONParser {
	return &JSONParser{
		container:    in,
		index:        0,
		marker:       []string{},
		logging:      options.logging,
		streamStable: options.streamStable,
		strict:       options.strict,
		logger:       []RepairLogEntry{},
	}
}

// JSONParser
// Description:
type JSONParser struct {
	container        string
	index            int
	marker           []string
	recursionDepth   int
	rstringDelimiter byte
	logging          bool
	streamStable     bool
	strict           bool
	logger           []RepairLogEntry
	err              error
	topLevelValues   []any
}

func (p *JSONParser) log(text string) {
	if !p.logging {
		return
	}
	start := p.index - 10
	if start < 0 {
		start = 0
	}
	if start > len(p.container) {
		start = len(p.container)
	}
	end := p.index + 10
	if end > len(p.container) {
		end = len(p.container)
	}
	if end < start {
		end = start
	}
	p.logger = append(p.logger, RepairLogEntry{Text: text, Context: p.container[start:end]})
}

func (p *JSONParser) fail(text string) {
	if p.err == nil {
		p.err = errors.New(text)
	}
	p.log(text)
}

const maxRecursionDepth = 1000

// parseJSON
//
//	Description:
//	receiver p
//	return any
func (p *JSONParser) parseJSON() any {
	// Prevent stack overflow by checking recursion depth
	p.recursionDepth++
	defer func() { p.recursionDepth-- }()

	if p.recursionDepth > maxRecursionDepth {
		p.fail("input nesting exceeds the supported parser recursion depth")
		return ""
	}

	startIndex := p.index
	consecutiveNoProgress := 0

	for {
		c, b := p.getByte(0)

		if !b {
			return ""
		}

		// Detect infinite loop: if we haven't moved forward in several iterations
		if p.index == startIndex {
			consecutiveNoProgress++
			if consecutiveNoProgress > 10 {
				return ""
			}
		} else {
			startIndex = p.index
			consecutiveNoProgress = 0
		}

		isInMarkers := len(p.marker) > 0

		// Smart quote dispatch — must check rune before ASCII-byte switch since getByte returns only first byte
		if isInMarkers {
			if asciiQuote, ok := getSmartQuoteByteAt(p.container, p.index, 0); ok {
				_, sz := utf8.DecodeRuneInString(p.container[p.index:])
				p.index += sz
				p.rstringDelimiter = asciiQuote
				return p.parseString()
			}
		}

		switch {
		case c == '(' && (isInMarkers || p.parenthesizedCanStartValue()):
			return p.parseParenthesized()
		case c == '{':
			p.index++
			return p.parseObject()
		case c == '[':
			p.index++
			return p.parseArray()
		case c == '}':
			return ""
		case !isInMarkers && p.index == 0 && c == '"':
			return p.parseString()
		case !isInMarkers && p.index == 0 && p.topLevelNumberCanStart(c):
			return p.parseNumber()
		case !isInMarkers && p.index == 0 && bytes.IndexByte([]byte{'t', 'f', 'n'}, byte(unicode.ToLower(rune(c)))) != -1:
			return p.parseString()
		case isInMarkers && (bytes.IndexByte([]byte{'"', '\''}, c) != -1 || isLetter(c)):
			return p.parseString()
		case isInMarkers && isASCIIDigitOrSign(c):
			return p.parseNumber()
		}

		p.index++
	}

}

func (p *JSONParser) parseParenthesized() any {
	p.index++
	values := p.parseArrayUntil(')')
	if len(values) == 1 {
		return values[0]
	}
	return values
}

func (p *JSONParser) parenthesizedCanStartValue() bool {
	offset := 1
	for {
		c, ok := p.getByte(offset)
		if !ok || !isSpace(c) {
			break
		}
		offset++
	}
	c, ok := p.getByte(offset)
	if !ok {
		return false
	}
	return isASCIIDigitOrSign(c) || c == '{' || c == '[' || c == '"' || c == '\'' || isLetter(c)
}

func (p *JSONParser) topLevelNumberCanStart(c byte) bool {
	if c >= '0' && c <= '9' {
		return true
	}
	if c == '.' {
		next, ok := p.getByte(1)
		return ok && next >= '0' && next <= '9'
	}
	if c != '-' {
		return false
	}
	offset := 1
	for {
		next, ok := p.getByte(offset)
		if !ok || !isSpace(next) {
			return ok && ((next >= '0' && next <= '9') || next == '.')
		}
		offset++
	}
}

// parseObject
//
//	Description:
//	receiver p
//	return map[string]any
func (p *JSONParser) parseObject() map[string]any {

	rst := make(map[string]any)
	seenKeys := make(map[string]bool)

	var c byte
	var b bool

	c, b = p.getByte(0)

	for b && c != '}' {
		p.skipWhitespaces()

		c, b = p.getByte(0)
		if b && c == ':' {
			p.index++
		}

		// Save rollback position for duplicate key detection
		rollbackIndex := p.index

		p.setMarker("object_key")
		p.skipWhitespaces()

		var key string
		_, b = p.getByte(0)
		for key == "" && b {
			currentIndex := p.index
			key = p.parseString().(string)
			if key == "" && p.strict {
				previous, hasPrevious := p.getByte(-1)
				if hasPrevious && isQuoteByte(previous) {
					p.fail("empty key found in strict mode")
					p.resetMarker()
					return rst
				}
			}

			c, b = p.getByte(0)
			if key == "" && b && c == ':' {
				key = "empty_placeholder"
				break
			} else if key == "" && p.index == currentIndex {
				p.index++
			}
		}

		// Duplicate key handling: split object on non-comma-separated duplicates
		if key != "" && seenKeys[key] {
			if p.strict {
				p.fail("duplicate key found in strict mode")
				p.resetMarker()
				return rst
			}
			// Check if the key was comma-separated (prev non-ws is ',' and next non-ws is ':')
			shouldSplit := !p.isCommaSeparatedKey(rollbackIndex)
			if shouldSplit {
				p.index = rollbackIndex - 1
				break
			}
			p.log("duplicate key found with a normal comma separator; keeping overwrite behavior")
			// comma-separated duplicate: standard overwrite behavior, continue
		}
		if key == "" && p.strict {
			p.fail("empty key found in strict mode")
			p.resetMarker()
			return rst
		}
		if key != "" {
			seenKeys[key] = true
		}

		p.skipWhitespaces()

		c, b = p.getByte(0)
		if b && c == '}' {
			continue
		}

		p.skipWhitespaces()

		c, b = p.getByte(0)
		if !b || c != ':' {
			if p.strict {
				p.fail("missing ':' after key in strict mode")
				p.resetMarker()
				return rst
			}
			p.log("missing ':' after key; continuing repair")
		}

		p.index++
		p.resetMarker()
		p.setMarker("object_value")
		if p.strict {
			p.skipWhitespaces()
			next, hasNext := p.getByte(0)
			if !hasNext || next == ',' || next == '}' || next == ']' {
				p.fail("parsed value is empty in strict mode")
				p.resetMarker()
				return rst
			}
		}
		value := p.parseJSON()

		p.resetMarker()
		if p.strict && value == "" {
			previous, hasPrevious := p.getByte(-1)
			if !hasPrevious || !isQuoteByte(previous) {
				p.fail("parsed value is empty in strict mode")
				return rst
			}
		}
		if key == "" && value == "" {
			continue
		}
		rst[key] = value

		c, b = p.getByte(0)
		if b && bytes.IndexByte([]byte{',', '\'', '"'}, c) != -1 {
			p.index++
		}

		p.skipWhitespaces()
		c, b = p.getByte(0)
	}

	c, b = p.getByte(0)
	if b && c != '}' {
		if p.strict {
			p.fail("parsed object is missing its closing brace in strict mode")
		} else {
			p.log("missing closing object brace; continuing repair")
		}
	}

	p.index++
	return rst
}

// parseArray parses a JSON array and handles malformed JSON where '}' is used
// instead of ']' to close an array. This fixes the issue where fields after
// the array were lost during repair.
//
// Problem Example:
//
//	Input:  {"items":[{"key":"value"}}}}],"size":50}
//	                           ^^^^
//	                           Extra '}' instead of ']'
//	Before: {"items":[{"key":"value"}]}              // size lost!
//	After:  {"items":[{"key":"value"}],"size":50}    // size preserved!
//
// Solution:
//
//  1. When encountering '}' in array context, use lookahead to determine if
//     it should end the array (treat '}' as ']') or continue parsing.
//
//  2. Check following characters:
//     - If '}' is followed by '}' or ']', treat as array end
//     - If '}' is followed by ',' or '{', array should continue
//
//     receiver p
//     return []any
func (p *JSONParser) parseArray() []any {
	return p.parseArrayUntil(']')
}

func (p *JSONParser) parseArrayUntil(closing byte) []any {

	rst := make([]any, 0)

	var c byte
	var b bool

	p.setMarker("array")

	c, b = p.getByte(0)

	for b && c != closing {

		p.skipWhitespaces()
		if c, b = p.getByte(0); b && c == closing {
			break
		}

		// PR #21: When encountering '}' in array context, determine if it should end the array
		// This fixes errors like "...}}}}]," (extra '}' instead of ']')
		c, b = p.getByte(0)
		if b && c == '}' {
			// Check if we are in an array context
			isInArrayContext := false
			for _, m := range p.marker {
				if m == "array" {
					isInArrayContext = true
					break
				}
			}
			if isInArrayContext {
				// Lookahead to determine if this '}' should end the array
				shouldEndArray := false
				lookahead := 1
				for {
					nextC, nextB := p.getByte(lookahead)
					if !nextB {
						break
					}
					if isSpace(nextC) {
						lookahead++
						continue
					}
					// If '}' is followed by ',' or '{', array should continue
					if nextC == ',' || nextC == '{' {
						shouldEndArray = false
						break
					}
					// If '}' is followed by '}' or ']', it might be array end
					if nextC == '}' || nextC == ']' {
						shouldEndArray = true
						break
					}
					// Other characters (like string start "), array should continue
					break
				}
				if shouldEndArray {
					// Treat '}' as ']' and end the array
					p.index++
					p.resetMarker()
					return rst
				}
			}
		}

		startIndex := p.index
		value := p.parseJSON()

		// An empty value ends the array, unless it is a quoted or parenthesised empty string
		if value == "" && !p.emptyStringValueAt(startIndex) {
			break
		}

		c, b = p.getByte(-1)
		if value == "..." && b && c == '.' {
		} else {
			rst = append(rst, value)
		}

		c, b = p.getByte(0)
		for b && (isSpace(c) || c == ',') {
			p.index++
			c, b = p.getByte(0)
		}

		// PR #21: Only break due to '}' when not in array context
		if p.getMarker() == "object_value" && c == '}' {
			// Check if we are in an array context
			isInArrayContext := false
			for _, m := range p.marker {
				if m == "array" {
					isInArrayContext = true
					break
				}
			}
			// Only break when not in array context
			if !isInArrayContext {
				break
			}
			// In array context, skip '}' and continue parsing
			p.index++
			c, b = p.getByte(0)
		}
	}

	c, b = p.getByte(0)
	if !b || c != closing {
		if p.strict {
			p.fail("parsed array is missing its closing bracket in strict mode")
		} else {
			p.log("missing closing array bracket; continuing repair")
		}
	}
	if b && c != closing {
		//nolint
		if c == ',' {
		}
		p.index--
	}

	p.index++
	p.resetMarker()
	return rst
}

// emptyStringValueAt reports whether the text from start up to the current
// position is an empty string, either quoted or wrapped in parentheses.
func (p *JSONParser) emptyStringValueAt(start int) bool {
	if p.index-start < 2 {
		return false
	}
	if isQuoteByte(p.container[start]) {
		return isQuoteByte(p.container[p.index-1])
	}
	return p.container[start] == '('
}

// parseString
//
//	Description:
//	receiver p
//	param quotes
//	return any
func (p *JSONParser) parseString() any {

	var missingQuotes, doubledQuotes = false, false
	var lStringDelimiter, rStringDelimiter byte = '"', '"'

	var c byte
	var b bool

	// If delimiter was set by caller (parseJSON for smart quotes), use it directly
	if p.rstringDelimiter != 0 {
		lStringDelimiter = p.rstringDelimiter
		rStringDelimiter = p.rstringDelimiter
		p.rstringDelimiter = 0
	} else {
		c, b = p.getByte(0)
		for b && !isQuoteByte(c) && !p.startsUnquotedText(c) && !isSmartQuoteAt(p.container, p.index, 0) {
			p.index++
			c, b = p.getByte(0)
		}

		if !b {
			return ""
		}

		// Handle smart/typographic quotes — detect before switch since getByte returns first byte only
		smartQuoteHandled := false
		if asciiQuote, ok := getSmartQuoteByteAt(p.container, p.index, 0); ok {
			_, sz := utf8.DecodeRuneInString(p.container[p.index:])
			p.index += sz
			rStringDelimiter = asciiQuote
			lStringDelimiter = asciiQuote
			smartQuoteHandled = true
		}

		switch {
		case c == '\'':

			lStringDelimiter = '\''
			rStringDelimiter = '\''
		case p.startsUnquotedText(c):

			if bytes.IndexByte([]byte{'t', 'f', 'n'}, byte(unicode.ToLower(rune(c)))) != -1 &&
				p.getMarker() != "object_key" {
				value := p.parseBooleanOrNull()
				if vs, ok := value.(string); !ok {
					return value
				} else {
					if vs != "" {
						return vs
					}
				}
			}

			p.log("found a literal instead of a quote; repairing string")
			missingQuotes = true
		}

		if !missingQuotes && !smartQuoteHandled {
			p.index++
		}
	}

	// Check for code fence block (```json ... ```) inside a string value
	if c, b := p.getByte(0); b && c == '`' {
		if val := p.parseJSONLLMBlock(); val != nil {
			return val
		}
	}

	c, b = p.getByte(0)

	if b && c == lStringDelimiter {
		i := 1
		nextC, nextB := p.getByte(i)
		// Skip all whitespace characters (space, newline, tab, etc.)
		for nextB && isSpace(nextC) {
			i++
			nextC, nextB = p.getByte(i)
		}

		// Fix for Issue #19: properly handle empty strings followed by structural characters
		if nextB && isStringBoundary(nextC) {
			// This is an empty string, skip the closing quote and return
			p.index++
			return ""
		}
		hasMore := nextB

		i = 1
		nextC, nextB = p.getByte(i)
		for nextB && nextC != rStringDelimiter {
			i++
			nextC, nextB = p.getByte(i)
		}

		c, b = p.getByte(i + 1)
		if nextB && b && c == rStringDelimiter {
			doubledQuotes = true
			if p.strict {
				p.fail("found doubled quotes followed by another quote in strict mode")
				return ""
			}
			p.index++
		} else if hasMore {
			p.index++
		}
	}

	// A brace or a comma is text if the string has its own closing quote
	nextQuote, closes := -1, false
	hasClosingQuote := func() bool {
		if !missingQuotes && p.index > nextQuote {
			nextQuote, closes = p.findClosingQuote(rStringDelimiter)
		}
		return closes
	}

	var rst []byte

	c, b = p.getByte(0)

	for b && c != rStringDelimiter {
		// Position 4: Check for smart/typographic quote that matches closing delimiter
		if smartMatch, ok := getSmartQuoteByteAt(p.container, p.index, 0); ok && smartMatch == rStringDelimiter {
			_, sz := utf8.DecodeRuneInString(p.container[p.index:])
			p.index += sz
			break
		}

		if !p.streamStable && p.getMarker() == "object_value" && c == ',' && p.commaStartsObjectMember() && !hasClosingQuote() {
			p.log("found a comma starting the next object member; closing partial string")
			break
		}
		if !p.streamStable && p.getMarker() == "object_value" && c == '}' && !hasClosingQuote() {
			p.log("found the object closing brace while repairing a partial string")
			break
		}

		if missingQuotes {
			if p.getMarker() == "object_key" && (c == ':' || c == '}' || isSpace(c)) {
				break
			} else if p.getMarker() == "array" && (c == ',' || c == ']') {
				break
			} else if !p.streamStable && p.getMarker() == "object_value" && bytes.IndexByte([]byte{',', '}'}, c) != -1 {

				rStringDelimiterMissing := true
				i := 1
				nextC, nextB := p.getByte(i)
				for nextB && nextC != rStringDelimiter {
					i++
					nextC, nextB = p.getByte(i)
				}

				if nextB {
					i++
					nextC, nextB = p.getByte(i)
				}

				for nextB && nextC == ' ' {
					i++
					nextC, nextB = p.getByte(i)
				}

				if nextB && bytes.IndexByte([]byte{',', '}'}, nextC) != -1 {
					rStringDelimiterMissing = false
				}

				if rStringDelimiterMissing {
					break
				}

			}
		}

		rst = append(rst, c)
		p.index++

		c, b = p.getByte(0)

		if len(rst) > 0 && rst[len(rst)-1] == '\\' {

			rst = rst[:len(rst)-1]
			if !b {
				if !p.streamStable {
					rst = append(rst, '\\')
				}
				continue
			}

			if r, size := p.unicodeEscape(); size > 0 {
				rst = utf8.AppendRune(rst, r)
				p.index += size
				c, b = p.getByte(0)
			} else if bytes.IndexByte([]byte{rStringDelimiter, 't', 'n', 'r', 'b', 'f', '\\'}, c) != -1 {

				escapeSeqs := map[byte]byte{
					't': '\t',
					'n': '\n',
					'r': '\r',
					'b': '\b',
					'f': '\f',
				}

				if ce, ok := escapeSeqs[c]; ok {
					rst = append(rst, ce)
				} else {
					rst = append(rst, c)
				}

				p.index++
				c, b = p.getByte(0)
			}
		}

		if c == rStringDelimiter {
			// Special handling for unescaped quotes inside string values (Issue #18)
			// Check if this quote is actually inside the string content
			// Skip this logic if we're handling doubled quotes
			if !missingQuotes && !doubledQuotes && p.getMarker() == "object_value" {
				i := 1
				nextC, nextB := p.getByte(i)

				// Skip whitespace after the quote
				for nextB && isSpace(nextC) {
					i++
					nextC, nextB = p.getByte(i)
				}

				// A missing comma: the next member starts right after this quote
				if nextB && nextC == rStringDelimiter && p.quotedKeyAt(i) {
					goto skipIssue18Logic
				}

				// The next key has no quotes, or the comma is a trailing one
				if nextB && nextC == ',' && p.commaEndsMember(i) {
					goto skipIssue18Logic
				}

				// Quick check for simple normal case: quote + structural char
				// For most cases, if quote is followed by , } ], it's the real end
				// Only need complex logic if comma is NOT followed by quote
				if nextB && bytes.IndexByte([]byte{',', '}', ']'}, nextC) != -1 {
					if nextC == ',' {
						// Check if comma followed by quote
						checkIdx := i + 1
						for {
							checkCh, checkOk := p.getByte(checkIdx)
							if !checkOk {
								break
							}
							if isSpace(checkCh) {
								checkIdx++
								continue
							}
							// If comma followed by quote, this is normal - don't interfere
							if checkCh == rStringDelimiter {
								goto skipIssue18Logic
							}
							// Comma not followed by quote, need complex logic
							break
						}
					} else {
						// Followed by } or ], this is definitely the end - don't interfere
						goto skipIssue18Logic
					}
				}

				// Collect all potential ending quotes (followed by structural chars)
				type candidate struct {
					pos       int
					afterChar byte
				}
				var candidates []candidate

				// Check current quote
				if nextB && bytes.IndexByte([]byte{',', '}', ']'}, nextC) != -1 {
					candidates = append(candidates, candidate{0, nextC})
				}

				// Scan forward for more potential endings
				j := i
				for j < 200 {
					nc, nb := p.getByte(j)
					if !nb {
						break
					}
					if nc == rStringDelimiter {
						afterQuote, afterQuoteB := p.getByte(j + 1)
						k := j + 1
						for afterQuoteB && isSpace(afterQuote) {
							k++
							afterQuote, afterQuoteB = p.getByte(k)
						}
						if afterQuoteB && bytes.IndexByte([]byte{',', '}', ']'}, afterQuote) != -1 {
							candidates = append(candidates, candidate{j, afterQuote})
						}
					}
					j++
				}

				// Pick the best candidate
				// Prefer: comma followed by quote (new key-value pair)
				bestIdx := -1
				for idx, cand := range candidates {
					if cand.afterChar == ',' {
						// Check what comes after comma
						checkPos := cand.pos + 2
						for {
							checkCh, checkOk := p.getByte(checkPos)
							if !checkOk {
								break
							}
							if isSpace(checkCh) {
								checkPos++
								continue
							}
							// If comma followed by quote, this is the real end
							if checkCh == rStringDelimiter {
								bestIdx = idx
								break
							}
							// Not followed by quote
							break
						}
						if bestIdx >= 0 {
							break
						}
					} else if bestIdx < 0 {
						// } or ] is also valid, use as fallback
						bestIdx = idx
					}
				}

				// If no good candidate, use first one
				if bestIdx < 0 && len(candidates) > 0 {
					bestIdx = 0
				}

				// If best candidate is not current quote, treat current as content
				if bestIdx > 0 || (bestIdx == 0 && len(candidates) > 0 && candidates[0].pos != 0) {
					rst = append(rst, c)
					p.index++
					c, b = p.getByte(0)
					continue
				}
			}
		skipIssue18Logic:

			if doubledQuotes && p.container[p.index+1] == rStringDelimiter {

			} else if missingQuotes && p.getMarker() == "object_value" {

				i := 1
				nextC, nextB := p.getByte(i)
				for nextB && bytes.IndexByte([]byte{rStringDelimiter, lStringDelimiter}, nextC) == -1 {
					i++
					nextC, nextB = p.getByte(i)
				}

				if nextB {
					i++
					nextC, nextB = p.getByte(i)
					for nextB && nextC == ' ' {
						i++
						nextC, nextB = p.getByte(i)
					}

					if nextB && nextC == ':' {
						p.index--
						c, b = p.getByte(0)
						break
					}
				}

			} else {

				i := 1
				nextC, nextB := p.getByte(i)
				checkCommaInObjectValue := true
				for nextB && bytes.IndexByte([]byte{rStringDelimiter, lStringDelimiter}, nextC) == -1 {

					if isLetter(c) {
						checkCommaInObjectValue = false
					}

					if (slices.Contains(p.marker, "object_key") && bytes.IndexByte([]byte{':', '}'}, nextC) != -1) ||
						(slices.Contains(p.marker, "object_value") && nextC == '}') ||
						(slices.Contains(p.marker, "array") && bytes.IndexByte([]byte{']', ','}, nextC) != -1) ||
						(checkCommaInObjectValue && p.getMarker() == "object_value" && nextC == ',') {
						break
					}

					i++
					nextC, nextB = p.getByte(i)
				}

				if nextC == ',' && p.getMarker() == "object_value" {
					i++
					nextC, nextB = p.getByte(i)
					for nextB && nextC != rStringDelimiter {
						i++
						nextC, nextB = p.getByte(i)
					}
					i++
					nextC, nextB = p.getByte(i)

					for nextB && nextC == ' ' {
						i++
						nextC, nextB = p.getByte(i)
					}

					if nextB && nextC == '}' {
						rst = append(rst, c)
						p.index++
						c, b = p.getByte(0)
					}
				} else if nextB && nextC == rStringDelimiter {

					if p.getMarker() == "object_value" {
						i++
						nextC, nextB = p.getByte(i)
						for nextB && nextC != rStringDelimiter {
							i++
							nextC, nextB = p.getByte(i)
						}
						i++
						nextC, nextB = p.getByte(i)
						for nextB && nextC != ':' {
							if bytes.IndexByte([]byte{',', lStringDelimiter, rStringDelimiter}, nextC) != -1 {
								break
							}
							i++
							nextC, nextB = p.getByte(i)
						}

						if nextC != ':' {
							rst = append(rst, c)
							p.index++
							c, b = p.getByte(0)
						}

					}

				}
			}
		}
	}

	if b && missingQuotes &&
		p.getMarker() == "object_key" &&
		isSpace(c) {
		p.skipWhitespaces()
		ci, bi := p.getByte(0)
		if !bi || bytes.IndexByte([]byte{':', ','}, ci) == -1 {
			return ""
		}
	}

	if !b || c != rStringDelimiter {
		if p.strict {
			p.fail("string is missing its closing quote in strict mode")
		} else {
			p.log("missed the closing quote; continuing repair")
		}
	} else {
		p.index++
	}

	result := string(rst)
	if !p.streamStable {
		result = strings.TrimRightFunc(result, unicode.IsSpace)
	}
	return result
}

// findClosingQuote returns the index of the next quote, and whether it closes the string: a comma,
// a closing bracket, a comment, another member or the end of the input follows it.
func (p *JSONParser) findClosingQuote(quote byte) (int, bool) {
	i := 0
	c, b := p.getByte(i)
	for b && c != quote {
		if smartMatch, ok := getSmartQuoteByteAt(p.container, p.index, i); ok && smartMatch == quote {
			break
		}
		if c == '\\' {
			i++
		}
		i++
		c, b = p.getByte(i)
	}
	index := p.index + i
	if !b {
		return index, false
	}

	_, size := utf8.DecodeRuneInString(p.container[index:])
	i += size
	c, b = p.getByte(i)
	for b && isSpace(c) {
		i++
		c, b = p.getByte(i)
	}
	return index, !b || isStringBoundary(c) || c == '/' || c == quote && p.quotedKeyAt(i)
}

// quotedKeyAt checks if a member starts at the given offset, where the opening quote
// of its key is. eg: `"key": 1`. The value must start like a JSON value.
func (p *JSONParser) quotedKeyAt(offset int) bool {
	quote, _ := p.getByte(offset)
	i := offset + 1
	c, b := p.getByte(i)
	for b && c != quote {
		if c == '\\' {
			i++
		}
		i++
		c, b = p.getByte(i)
	}
	if !b || i == offset+1 {
		return false
	}

	skipSpaces := func() {
		i++
		c, b = p.getByte(i)
		for b && isSpace(c) {
			i++
			c, b = p.getByte(i)
		}
	}
	skipSpaces()
	if !b || c != ':' {
		return false
	}
	skipSpaces()
	return b && (c == quote || c == '{' || c == '[' || isASCIIDigitOrSign(c) || strings.IndexByte("tfnTFN", c) >= 0)
}

// commaEndsMember checks if the comma at the given offset, right after a quote, ends
// the member. eg: `, key: 1`, a trailing `, }` or the end of the input.
func (p *JSONParser) commaEndsMember(offset int) bool {
	rest := strings.TrimLeft(p.container[p.index+offset+1:], " \t\r\n")
	if rest == "" || rest[0] == '}' {
		return true
	}
	end := strings.IndexAny(rest, " \t\r\n,:'\"{}[]")
	return end > 0 && strings.HasPrefix(strings.TrimLeft(rest[end:], " \t\r\n"), ":")
}

// isASCIIDigitOrSign returns true for bytes that parseNumber actually accepts:
// ASCII digits, minus sign, and decimal point. Avoids routing Unicode
// number-category bytes (e.g. 0xB2 '²') into parseNumber where they
// cannot be consumed and would cause infinite recursion (issue #23).
func isASCIIDigitOrSign(c byte) bool {
	return (c >= '0' && c <= '9') || c == '-' || c == '.'
}

// isCommaSeparatedKey checks if the key at rollbackIndex was preceded by a comma
// (meaning it's a normal comma-separated duplicate, not a split-worthy duplicate).
func (p *JSONParser) isCommaSeparatedKey(rollbackIndex int) bool {
	idx := rollbackIndex - 1
	for idx >= 0 {
		c := p.container[idx]
		if !isSpace(c) {
			return c == ','
		}
		idx--
	}
	return false
}

// parseNumber
//
//	Description:
//	receiver p
//	return any
func (p *JSONParser) parseNumber() any {
	var rst []byte

	numberChars := []byte{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '-', '.', 'e', 'E', '/', ','}

	var c byte
	var b bool

	startIndex := p.index
	c, b = p.getByte(0)

	isArray := p.getMarker() == "array"

	for b && (bytes.IndexByte(numberChars, c) != -1 && (c != ',' || !isArray && !p.commaStartsObjectMember()) ||
		c == '+' && len(rst) > 0 && (rst[len(rst)-1] == 'e' || rst[len(rst)-1] == 'E')) {
		rst = append(rst, c)
		p.index++
		c, b = p.getByte(0)
	}

	next, _ := utf8.DecodeRuneInString(p.container[p.index:])
	if unicode.IsLetter(next) && len(p.marker) > 0 && len(rst) > 0 && bytes.IndexByte(rst, ',') == -1 {
		// Text that starts with a number, such as 10px.
		p.index = startIndex
		return p.parseString()
	}

	if len(rst) > 1 && bytes.IndexByte([]byte{'-', 'e', 'E', '/', ','}, rst[len(rst)-1]) != -1 {
		rst = rst[:len(rst)-1]
		p.index--
	}

	switch {
	case len(rst) == 0:
		// Nothing consumed — advance past this byte so parseJSON makes progress
		// instead of looping back here forever (issue #23).
		p.index++
		return ""
	case bytes.IndexByte(rst, ',') != -1:
		return string(rst)
	case bytes.IndexByte(rst, '.') != -1,
		bytes.IndexByte(rst, 'e') != -1,
		bytes.IndexByte(rst, 'E') != -1:
		if r, err := strconv.ParseFloat(string(rst), 64); err == nil {
			return r
		}
	case string(rst) == "-":
		// Avoid infinite recursion by returning 0 instead
		return 0
	default:
		if r, err := strconv.Atoi(string(rst)); err == nil {
			return r
		}
	}

	if json.Valid(rst) {
		// Too large for int or float64, so keep the digits.
		return json.Number(rst)
	}
	// Not a number after all, such as 2024-01-02.
	return string(rst)
}

// parseBooleanOrNull
//
//	Description:
//	receiver p
//	return any
func (p *JSONParser) parseBooleanOrNull() any {

	startingIndex := p.index

	literals := []struct {
		text  string
		value any
	}{
		{text: "true", value: true},
		{text: "false", value: false},
		{text: "null", value: nil},
		{text: "none", value: nil},
	}

	for _, literal := range literals {
		p.index = startingIndex
		for index := 0; index < len(literal.text); index++ {
			c, ok := p.getByte(0)
			if !ok || byte(unicode.ToLower(rune(c))) != literal.text[index] {
				break
			}
			p.index++
			if index == len(literal.text)-1 {
				next, hasNext := p.getByte(0)
				if !hasNext || isLiteralBoundary(next) {
					return literal.value
				}
			}
		}
	}

	p.index = startingIndex
	return ""
}

// isSpace reports whether c is an ASCII space. The bytes 0x85 and 0xA0 are spaces in
// Latin-1, but in UTF-8 they are the last byte of letters such as 'م' and 'à'.
func isSpace(c byte) bool {
	return c < utf8.RuneSelf && unicode.IsSpace(rune(c))
}

// isLetter reports whether c is an ASCII letter or the first byte of a non-ASCII character.
func isLetter(c byte) bool {
	if c >= utf8.RuneSelf {
		return utf8.RuneStart(c)
	}
	return unicode.IsLetter(rune(c))
}

// startsUnquotedText reports whether c, the byte at the current position, can start a key or value without quotes.
func (p *JSONParser) startsUnquotedText(c byte) bool {
	if c == '-' || c == '.' {
		c, _ = p.getByte(1)
	} else if isLetter(c) {
		return true
	}
	return c >= '0' && c <= '9'
}

func isLiteralBoundary(c byte) bool {
	return isSpace(c) || bytes.IndexByte([]byte{',', ')', ']', '}'}, c) != -1
}

// isStringBoundary reports whether c can terminate a string value: a comma or
// the closing bracket of the surrounding array, object or parenthesised tuple.
func isStringBoundary(c byte) bool {
	return bytes.IndexByte([]byte{',', ')', ']', '}'}, c) != -1
}

func (p *JSONParser) commaStartsObjectMember() bool {
	offset := 1
	for {
		c, ok := p.getByte(offset)
		if !ok || !isSpace(c) {
			break
		}
		offset++
	}
	c, ok := p.getByte(offset)
	if !ok || c == '}' {
		return true
	}
	if c == '`' {
		offset++
		for {
			current, exists := p.getByte(offset)
			if !exists || (!isLetter(current) && !unicode.IsDigit(rune(current)) && current != '_' && current != '-') {
				break
			}
			offset++
		}
	} else if c == '"' || c == '\'' {
		quote := c
		offset++
		for {
			current, exists := p.getByte(offset)
			if !exists {
				return false
			}
			if current == '\\' {
				offset += 2
				continue
			}
			if current == quote {
				offset++
				break
			}
			offset++
		}
	} else {
		for {
			current, exists := p.getByte(offset)
			if !exists || (!isLetter(current) && !unicode.IsDigit(rune(current)) && current != '_' && current != '-') {
				break
			}
			offset++
		}
	}
	for {
		current, exists := p.getByte(offset)
		if !exists || !isSpace(current) {
			return exists && current == ':'
		}
		offset++
	}
}

// parseJSONLLMBlock attempts to parse a ```json ... ``` code fence block.
// Returns the parsed JSON value if successful, or nil if not a valid code fence.
func (p *JSONParser) parseJSONLLMBlock() any {
	// Check for ```json prefix (7 bytes)
	if p.index+7 > len(p.container) {
		return nil
	}
	if p.container[p.index:p.index+7] != "```json" {
		return nil
	}
	// Find closing ```
	i := p.index + 7
	for i+3 <= len(p.container) {
		if p.container[i] == '`' && p.container[i+1] == '`' && p.container[i+2] == '`' {
			p.index = i + 3
			p.skipWhitespaces()
			return p.parseJSON()
		}
		i++
	}
	return nil
}

// unicodeEscape decodes the uXXXX escape at the current position, just after
// its backslash, and joins a surrogate pair into one rune. The returned size is
// the number of bytes to skip, or 0 if there is no complete escape here.
func (p *JSONParser) unicodeEscape() (rune, int) {
	first, ok := p.hexEscape(0)
	if !ok {
		return 0, 0
	}
	if utf16.IsSurrogate(first) {
		if c, b := p.getByte(5); b && c == '\\' {
			if second, ok := p.hexEscape(6); ok {
				if r := utf16.DecodeRune(first, second); r != unicode.ReplacementChar {
					return r, 11
				}
			}
		}
	}
	// AppendRune writes U+FFFD for a lone surrogate, as encoding/json does.
	return first, 5
}

// hexEscape reads the uXXXX sequence at the given offset.
func (p *JSONParser) hexEscape(offset int) (rune, bool) {
	start := p.index + offset
	if start+5 > len(p.container) || p.container[start] != 'u' {
		return 0, false
	}
	value, err := strconv.ParseUint(p.container[start+1:start+5], 16, 16)
	if err != nil {
		return 0, false
	}
	return rune(value), true
}

// currentChar
//
//	Description:
//	receiver p
//	return byte
//	return bool
func (p *JSONParser) getByte(count int) (byte, bool) {
	if p.index+count < 0 || p.index+count >= len(p.container) {
		return ' ', false
	}

	return p.container[p.index+count], true
}

// skipWhitespaces
//
//	Description:
//	receiver p
func (p *JSONParser) skipWhitespaces() {
	for p.index < len(p.container) {
		r, size := utf8.DecodeRuneInString(p.container[p.index:])
		if !unicode.IsSpace(r) {
			break
		}
		p.index += size
	}
}

// setMarker
//
//	@Description:
//	@receiver p
//	@param in
func (p *JSONParser) setMarker(in string) {
	if in != "" {
		p.marker = append(p.marker, in)
	}
}

// resetMarker
//
//	@Description:
//	@receiver p
func (p *JSONParser) resetMarker() {
	if len(p.marker) > 0 {
		p.marker = p.marker[:len(p.marker)-1]
	}
}

// getMarker
//
//	@Description:
//	@receiver p
//	@return string
func (p *JSONParser) getMarker() string {
	if len(p.marker) > 0 {
		return p.marker[len(p.marker)-1]
	}

	return ""
}

// JSONMarshal
//
//	Description: ref https://stackoverflow.com/questions/28595664/how-to-stop-json-marshal-from-escaping-and
//	param t
//	return []byte
//	return error
func JSONMarshal(t any) ([]byte, error) {
	buffer := &bytes.Buffer{}
	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(t)
	return buffer.Bytes(), err
}
