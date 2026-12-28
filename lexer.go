package ipsum

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
)

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokNumber
	tokIdent
	tokVar // {name}
	tokPlus
	tokMinus
	tokStar
	tokSlash
	tokLParen
	tokRParen
)

type token struct {
	kind tokenKind
	text string  // source text (identifier name for tokIdent and tokVar)
	num  float64 // value of a tokNumber
	pos  int     // 1-based column of the first rune
}

func (t token) describe() string {
	switch t.kind {
	case tokEOF:
		return "end of formula"
	case tokNumber:
		return "number " + t.text
	case tokIdent:
		return "identifier " + strconv.Quote(t.text)
	case tokVar:
		return "variable {" + t.text + "}"
	default:
		return strconv.Quote(t.text)
	}
}

// tokenize splits src into tokens. The returned slice always ends with a
// tokEOF token.
func tokenize(src string) ([]token, error) {
	rs := []rune(src)
	var toks []token
	for i := 0; i < len(rs); {
		r := rs[i]
		pos := i + 1
		switch {
		case unicode.IsSpace(r):
			i++
		case isDigit(r) || (r == '.' && i+1 < len(rs) && isDigit(rs[i+1])):
			tok, next, err := lexNumber(rs, i)
			if err != nil {
				return nil, err
			}
			toks = append(toks, tok)
			i = next
		case isIdentStart(r):
			j := scanIdent(rs, i)
			toks = append(toks, token{kind: tokIdent, text: string(rs[i:j]), pos: pos})
			i = j
		case r == '{':
			j := i + 1
			for j < len(rs) && unicode.IsSpace(rs[j]) {
				j++
			}
			if j >= len(rs) || !isIdentStart(rs[j]) {
				return nil, newError(ErrSyntax, pos, "expected variable name after '{'")
			}
			k := scanIdent(rs, j)
			name := string(rs[j:k])
			for k < len(rs) && unicode.IsSpace(rs[k]) {
				k++
			}
			if k >= len(rs) || rs[k] != '}' {
				return nil, newError(ErrSyntax, pos, "missing '}' after variable {%s", name)
			}
			toks = append(toks, token{kind: tokVar, text: name, pos: pos})
			i = k + 1
		default:
			kind, ok := operators[r]
			if !ok {
				return nil, newError(ErrSyntax, pos, "unexpected character %q", r)
			}
			toks = append(toks, token{kind: kind, text: string(r), pos: pos})
			i++
		}
	}
	return append(toks, token{kind: tokEOF, pos: len(rs) + 1}), nil
}

var operators = map[rune]tokenKind{
	'+': tokPlus,
	'-': tokMinus,
	'*': tokStar,
	'/': tokSlash,
	'(': tokLParen,
	')': tokRParen,
}

// lexNumber scans a number starting at rs[start]. It returns the token and
// the index of the first rune after it.
func lexNumber(rs []rune, start int) (token, int, error) {
	pos := start + 1
	i := start
	for i < len(rs) && isDigit(rs[i]) {
		i++
	}
	if i < len(rs) && (rs[i] == '.' || rs[i] == ',') {
		if i+1 >= len(rs) || !isDigit(rs[i+1]) {
			return token{}, 0, newError(ErrSyntax, pos, "malformed number %q: expected digit after %q",
				string(rs[start:i+1]), rs[i])
		}
		i++
		for i < len(rs) && isDigit(rs[i]) {
			i++
		}
	}
	if i < len(rs) && (rs[i] == 'e' || rs[i] == 'E') {
		j := i + 1
		if j < len(rs) && (rs[j] == '+' || rs[j] == '-') {
			j++
		}
		// Only treat it as an exponent if digits follow; otherwise "2e" is
		// the number 2 followed by the identifier e.
		if j < len(rs) && isDigit(rs[j]) {
			for j < len(rs) && isDigit(rs[j]) {
				j++
			}
			i = j
		}
	}
	// Reject "1.2.3" and "1,2,3" instead of silently reading "1.2".
	if i < len(rs) && (rs[i] == '.' || rs[i] == ',' || isDigit(rs[i])) {
		return token{}, 0, newError(ErrSyntax, pos, "malformed number %q", string(rs[start:i+1]))
	}
	text := string(rs[start:i])
	v, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", "."), 64)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return token{}, 0, newError(ErrMath, pos, "number %s is out of range", text)
		}
		return token{}, 0, newError(ErrSyntax, pos, "malformed number %q", text)
	}
	return token{kind: tokNumber, text: text, num: v, pos: pos}, i, nil
}

func scanIdent(rs []rune, start int) int {
	i := start + 1
	for i < len(rs) && isIdentPart(rs[i]) {
		i++
	}
	return i
}

func isDigit(r rune) bool      { return r >= '0' && r <= '9' }
func isIdentStart(r rune) bool { return r == '_' || unicode.IsLetter(r) }
func isIdentPart(r rune) bool  { return isIdentStart(r) || isDigit(r) }

// isIdentifier reports whether s is a valid function, constant or variable
// name.
func isIdentifier(s string) bool {
	rs := []rune(s)
	return len(rs) > 0 && isIdentStart(rs[0]) && scanIdent(rs, 0) == len(rs)
}
