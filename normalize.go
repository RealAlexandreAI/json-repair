package jsonrepair

import (
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"
)

// normalizeInput preprocesses the input string to handle common variations
// found in LLM output, especially from Chinese/multilingual models:
//
//   - Full-width structural chars (｛｝［］：，) outside of strings → ASCII equivalents
//   - Code fences (```json ... ```) stripped from start/end
//   - Line comments (// ..., # ...) and block comments (/* ... */)
//
// NOTE: Quote variants (curly/typographic quotes) are NOT normalized here
// because blanket replacement would break string literals that contain
// literal quote characters (e.g. URLs with embedded quotes). Instead,
// the parser itself recognizes curly/typographic quotes as string
// delimiters on the fly.
//
// Input that is already valid JSON is returned as is, because these variations
// can only be content of its strings.
func normalizeInput(src string) string {
	if json.Valid([]byte(src)) {
		return src
	}

	return stripCodeFencesAndComments(normalizePunctuation(src))
}

// normalizePunctuation replaces full-width punctuation with ASCII equivalents.
// Preserves content inside string literals, where it is ordinary Chinese or
// Japanese text. eg: `{"text": "你好，世界"}`.
// Does NOT touch quote characters — those are handled by the parser.
func normalizePunctuation(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))

	// Brackets at the end of the input are structural even if a quote is missing
	end := len(strings.TrimRightFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("]}］｝", r)
	}))

	i := 0
	var str *quotedText
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])

		quoted := str != nil
		switch {
		case !quoted:
			str = newQuotedText(s, i)
			quoted = str != nil
		case i >= end || r == '，' && quotedKeyFollows(s, i+size):
			str, quoted = nil, false
		case r == '\\' && i+1 < len(s):
			size++
		case str.endsAt(s, i):
			str = nil
		}
		if quoted {
			sb.WriteString(s[i : i+size])
			i += size
			continue
		}

		switch r {
		case '\uff5b': // ｛ → {
			sb.WriteByte('{')
		case '\uff5d': // ｝ → }
			sb.WriteByte('}')
		case '\uff3b': // ［ → [
			sb.WriteByte('[')
		case '\uff3d': // ］ → ]
			sb.WriteByte(']')
		case '\uff1a': // ： → :
			sb.WriteByte(':')
		case '\uff0c': // ， → ,
			sb.WriteByte(',')
		case '\uff1b': // ； → ;
			sb.WriteByte(';')
		default:
			sb.WriteString(s[i : i+size])
		}
		i += size
	}

	return sb.String()
}

// quotedText tells which quote ends a string while its text is scanned.
type quotedText struct {
	quote byte // the opening quote, curly quotes as their ASCII equivalent
	ascii bool // the opening quote is an ASCII quote

	next int  // position of the next ASCII quote, valid until it is passed
	ends bool // the ASCII quote at next ends the string
	open int  // opening curly quotes in the text that are not closed yet
}

// newQuotedText returns the state of the string that starts with the quote at
// position i, or nil if there is none. A quote right after a letter or digit is
// an apostrophe, or the end of a string without an opening quote.
func newQuotedText(s string, i int) *quotedText {
	if r, _ := utf8.DecodeLastRuneInString(s[:i]); unicode.IsLetter(r) || unicode.IsDigit(r) {
		return nil
	}
	if isQuoteByte(s[i]) {
		return &quotedText{quote: s[i], ascii: true, next: i}
	}
	if quote, ok := getSmartQuoteByteAt(s, i, 0); ok {
		return &quotedText{quote: quote, next: i}
	}
	return nil
}

// endsAt reports whether the string ends with the character at position i.
// It must be called for each character of the text that is not escaped.
//
// Curly quotes are ordinary text in a string that has ASCII quotes, such as in
// `"他说“你好”，然后"`. They only end it if the ASCII quote is missing, such as
// in `{"key”: 1}`.
func (q *quotedText) endsAt(s string, i int) bool {
	if s[i] == q.quote {
		return quoteEndsString(s, i+1)
	}
	if quote, ok := getSmartQuoteByteAt(s, i, 0); !ok || quote != q.quote {
		return false
	}
	r, size := utf8.DecodeRuneInString(s[i:])
	if !q.ascii {
		return quoteEndsString(s, i+size)
	}
	if q.hasASCIIEnd(s, i) {
		return false
	}
	if q.open > 0 && !isOpeningSmartQuote(r) {
		q.open--
		return false
	}
	if quoteEndsString(s, i+size) {
		return true
	}
	if isOpeningSmartQuote(r) {
		q.open++
	}
	return false
}

// hasASCIIEnd reports whether the next ASCII quote after position i ends the string.
func (q *quotedText) hasASCIIEnd(s string, i int) bool {
	if i >= q.next {
		q.next = nextQuote(s, i, q.quote)
		q.ends = q.next < len(s) && quoteEndsString(s, q.next+1)
	}
	return q.ends
}

// nextQuote returns the position of the next ASCII quote that is not escaped,
// or len(s) if there is none.
func nextQuote(s string, i int, quote byte) int {
	for i < len(s) && s[i] != quote {
		if s[i] == '\\' {
			i++
		}
		i++
	}
	return min(i, len(s))
}

// quoteEndsString reports whether a quote before position i ends its string.
// What follows must be structural, a comment, a code fence or another quote.
func quoteEndsString(s string, i int) bool {
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	if i >= len(s) || strings.IndexByte(",:)]}/#`\"'", s[i]) >= 0 {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	return strings.ContainsRune("，：；］｝", r) || asciiQuoteForSmart(r) != 0
}

// quotedKeyFollows reports whether a quoted key and its colon start at position
// i. The comma before it then ends a string without a closing quote.
// eg: `{"a"： "b， "c"： 1}`.
func quotedKeyFollows(s string, i int) bool {
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	if i >= len(s) || !isQuoteByte(s[i]) || quoteEndsString(s, i+1) {
		return false
	}
	i = nextQuote(s, i+1, s[i]) + 1
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	return i < len(s) && (s[i] == ':' || strings.HasPrefix(s[i:], "："))
}

// isOpeningSmartQuote returns true if the rune is a curly quote that opens a quotation.
func isOpeningSmartQuote(r rune) bool {
	return r == '\u201c' || r == '\u201e' || r == '\u2018'
}

// isQuoteByte returns true if the byte is an ASCII quote character.
func isQuoteByte(c byte) bool {
	return c == '"' || c == '\''
}

// isSmartDoubleQuote returns true if the rune is a typographic/curly double quote
// or full-width quotation mark.
func isSmartDoubleQuote(r rune) bool {
	return r == '\u201c' || // " LEFT DOUBLE QUOTATION MARK
		r == '\u201d' || // " RIGHT DOUBLE QUOTATION MARK
		r == '\u201e' || // „ DOUBLE LOW-9 QUOTATION MARK
		r == '\uff02' // ＂ FULLWIDTH QUOTATION MARK
}

// isSmartSingleQuote returns true if the rune is a typographic/curly single quote
// or full-width apostrophe.
func isSmartSingleQuote(r rune) bool {
	return r == '\u2018' || // ' LEFT SINGLE QUOTATION MARK
		r == '\u2019' || // ' RIGHT SINGLE QUOTATION MARK
		r == '\uff07' // ＇ FULLWIDTH APOSTROPHE
}

// asciiQuoteForSmart maps a smart quote rune to its ASCII equivalent byte.
// Returns 0 if the rune is not a smart quote.
func asciiQuoteForSmart(r rune) byte {
	if isSmartDoubleQuote(r) {
		return '"'
	}
	if isSmartSingleQuote(r) {
		return '\''
	}
	return 0
}

// stripCodeFencesAndComments removes Markdown wrappers and comments while
// keeping their content inside string literals.
func stripCodeFencesAndComments(s string) string {
	s = strings.TrimSpace(s)

	// Strip leading fence: ```json, ```, ```JSON, etc.
	for _, prefix := range []string{"```json", "```JSON", "```"} {
		if strings.HasPrefix(s, prefix) {
			s = s[len(prefix):]
			break
		}
	}

	s = strings.TrimSpace(s)
	closingFence := strings.LastIndex(s, "```")
	var sb strings.Builder
	sb.Grow(len(s))

	i := 0
	inString := false
	var stringDelim byte
	inUnquoted := false

	for i < len(s) {
		// The last fence can be part of a Markdown example in a string.
		// A fence at the very end can still close a block with a missing quote.
		if i == closingFence && (!inString || i+3 == len(s)) {
			return strings.TrimSpace(sb.String())
		}
		c := s[i]

		quote, width := c, 1
		if c >= utf8.RuneSelf {
			r, size := utf8.DecodeRuneInString(s[i:])
			quote, width = asciiQuoteForSmart(r), size
		}

		switch {
		case inString:
			if c == '\\' && i+1 < len(s) {
				width++
			} else if quote == stringDelim {
				// An unescaped quote in the text need not end the string.
				j := i + width
				for j < len(s) && isSpace(s[j]) {
					j++
				}
				if j >= len(s) || j == closingFence || isStringBoundary(s[j]) ||
					s[j] == ':' || s[j] == stringDelim {
					inString = false
					inUnquoted = false
				}
			}
		case isQuoteByte(quote) && (c < utf8.RuneSelf || !inUnquoted):
			inString = true
			stringDelim = quote
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			i += 2
			for i < len(s) && s[i] != '\n' && s[i] != '\r' {
				i++
			}
			continue
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			i += 2
			for i < len(s)-1 {
				if s[i] == '*' && s[i+1] == '/' {
					i += 2
					break
				}
				i++
			}
			continue
		case c == '#':
			for i < len(s) && s[i] != '\n' && s[i] != '\r' {
				i++
			}
			continue
		default:
			// The first letter or digit starts a key or value without quotes.
			// Spaces and line breaks don't end it; structural characters do.
			// Smart quotes inside such text are content, like the apostrophe in Don’t.
			r, _ := utf8.DecodeRuneInString(s[i:])
			switch {
			case r == '{' || r == '[' || r == '(' || r == ':' || r == ',' || r == ';' ||
				r == '}' || r == ']' || r == ')':
				inUnquoted = false
			case unicode.IsSpace(r) || r == '\uFEFF':
			case isLetter(c) || isASCIIDigitOrSign(c):
				inUnquoted = true
			}
		}

		sb.WriteString(s[i : i+width])
		i += width
	}

	return sb.String()
}

// getSmartQuoteByteAt checks if the byte at position index+offset in the
// container string is the start of a smart/typographic quote (UTF-8 multi-byte).
// If so, returns the ASCII equivalent byte and true. Otherwise returns 0, false.
func getSmartQuoteByteAt(container string, index int, offset int) (byte, bool) {
	pos := index + offset
	if pos < 0 || pos >= len(container) {
		return 0, false
	}
	r, _ := utf8.DecodeRuneInString(container[pos:])
	ascii := asciiQuoteForSmart(r)
	if ascii != 0 {
		return ascii, true
	}
	return 0, false
}

// isSmartQuoteAt returns true if the byte at position index+offset is
// the start of a smart/typographic quote.
func isSmartQuoteAt(container string, index int, offset int) bool {
	_, ok := getSmartQuoteByteAt(container, index, offset)
	return ok
}
