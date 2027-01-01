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
//   - Full-width structural chars (｛｝［］：，) → ASCII equivalents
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
// Does NOT touch quote characters — those are handled by the parser.
func normalizePunctuation(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))

	i := 0
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])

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
