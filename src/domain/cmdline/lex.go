// Package cmdline compares shell command lines by meaning, for the reflex
// cards: two lines are equal when a shell would run the same commands with
// the same options and operands, whatever the option order, grouping,
// long/short spelling or quoting style. It never runs anything.
package cmdline

import (
	"errors"
	"strings"
)

// MaxLen bounds an input line (bytes).
const MaxLen = 1000

// Errors for lines that cannot be compared.
var (
	ErrEmpty    = errors.New("empty command line")
	ErrTooLong  = errors.New("command line is too long")
	ErrUnclosed = errors.New("unclosed quote or bracket")
)

// lit marks, inside a lexed word, that the next character was quoted and so
// is not special to the shell. A learner cannot type it: Clean drops
// control characters.
const lit = '\x01'

// special characters mean something to the shell when they are not quoted.
const special = "*?[]$~`|&;<>()# \t\\!"

type token struct {
	op   string // "|", "&&", ";", ">", "2>", ... ; "" for a word
	word string
}

// Clean undoes what phone keyboards do to a typed command (smart quotes,
// long dashes, full-width characters) and drops control characters.
func Clean(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '‘' || r == '’' || r == '′':
			b.WriteByte('\'')
		case r == '“' || r == '”' || r == '″':
			b.WriteByte('"')
		case r == '—' || r == '–':
			b.WriteString("--")
		case r == '…':
			b.WriteString("...")
		case r == '\u3000' || r == '\u00a0' || r == '\t':
			b.WriteByte(' ')
		case r >= '！' && r <= '～':
			b.WriteRune(r - '！' + '!')
		case r < 0x20 || r == 0x7f:
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// braceList reports whether a quoted word would have been brace-expanded.
func braceList(s string) bool {
	i := strings.IndexByte(s, '{')
	if i < 0 {
		return false
	}
	j := strings.IndexByte(s[i:], '}')
	return j > 0 && (strings.Contains(s[i:i+j], ",") || strings.Contains(s[i:i+j], ".."))
}

// matching returns the index after the bracket that closes the one at s[i].
func matching(s string, i int, open, shut byte) (int, error) {
	depth := 0
	var quote byte
	for ; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '\\':
			i++
		case c == open:
			depth++
		case c == shut:
			depth--
			if depth == 0 {
				return i + 1, nil
			}
		}
	}
	return 0, ErrUnclosed
}

// lex splits a line into words and operators.
func lex(s string) ([]token, error) {
	var out []token
	var w strings.Builder
	inWord := false
	flush := func() {
		if inWord {
			out = append(out, token{word: w.String()})
			w.Reset()
			inWord = false
		}
	}
	literal := func(chunk string) {
		inWord = true
		braces := braceList(chunk)
		for i := 0; i < len(chunk); i++ {
			if strings.IndexByte(special, chunk[i]) >= 0 || (braces && (chunk[i] == '{' || chunk[i] == '}')) {
				w.WriteByte(lit)
			}
			w.WriteByte(chunk[i])
		}
	}
	// substitution copies $(...) in canonical form.
	substitution := func(i int) (int, error) {
		end, err := matching(s, i+1, '(', ')')
		if err != nil {
			return 0, err
		}
		inner, err := Canonical(s[i+2 : end-1])
		if err != nil {
			return 0, err
		}
		inWord = true
		w.WriteString("$(" + inner + ")")
		return end, nil
	}
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t':
			flush()
			i++
		case c == '\'':
			j := strings.IndexByte(s[i+1:], '\'')
			if j < 0 {
				return nil, ErrUnclosed
			}
			literal(s[i+1 : i+1+j])
			i += j + 2
		case c == '"':
			i++
			inWord = true
			closed := false
			for i < len(s) {
				if s[i] == '"' {
					closed = true
					i++
					break
				}
				switch {
				case s[i] == '\\' && i+1 < len(s) && strings.IndexByte("\"\\$`", s[i+1]) >= 0:
					literal(s[i+1 : i+2])
					i += 2
				case s[i] == '$' && i+1 < len(s) && s[i+1] == '(':
					end, err := substitution(i)
					if err != nil {
						return nil, err
					}
					i = end
				case s[i] == '$':
					w.WriteByte('$')
					i++
				default:
					literal(s[i : i+1])
					i++
				}
			}
			if !closed {
				return nil, ErrUnclosed
			}
		case c == '\\':
			if i+1 >= len(s) {
				return nil, ErrUnclosed
			}
			literal(s[i+1 : i+2])
			i += 2
		case c == '`':
			j := strings.IndexByte(s[i+1:], '`')
			if j < 0 {
				return nil, ErrUnclosed
			}
			inner, err := Canonical(s[i+1 : i+1+j])
			if err != nil {
				return nil, err
			}
			inWord = true
			w.WriteString("$(" + inner + ")")
			i += j + 2
		case c == '$' && i+1 < len(s) && s[i+1] == '(':
			end, err := substitution(i)
			if err != nil {
				return nil, err
			}
			i = end
		case (c == '<' || c == '>') && i+1 < len(s) && s[i+1] == '(':
			end, err := matching(s, i+1, '(', ')')
			if err != nil {
				return nil, err
			}
			inner, err := Canonical(s[i+2 : end-1])
			if err != nil {
				return nil, err
			}
			flush()
			out = append(out, token{word: string(c) + "(" + inner + ")"})
			i = end
		case c == '|' || c == ';' || (c == '&' && !(i+1 < len(s) && s[i+1] == '>')):
			flush()
			op := string(c)
			if i+1 < len(s) && s[i+1] == c && c != ';' {
				op += string(c)
			}
			out = append(out, token{op: op})
			i += len(op)
		case c == '<' || c == '>' || c == '&':
			// A redirection, with the file descriptor typed just before it.
			fd := ""
			if inWord && (w.String() == "0" || w.String() == "1" || w.String() == "2") {
				fd = w.String()
				w.Reset()
				inWord = false
			}
			flush()
			j := i + 1
			for j < len(s) && strings.IndexByte("<>&", s[j]) >= 0 && j-i < 3 {
				j++
			}
			out = append(out, token{op: fd + s[i:j]})
			i = j
		case c == '#' && !inWord:
			i = len(s) // a comment
		default:
			inWord = true
			w.WriteByte(c)
			i++
		}
	}
	flush()
	return out, nil
}
