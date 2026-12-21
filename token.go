package main

import "fmt"

type tokenType int

const (
	KW_INT tokenType = iota
	KW_IF
	KW_ELSE
	KW_WHILE
	KW_RETURN
	VAR
	INT_LIT
	ASSIGN
	REL_OP
	ARITH_OP
	LPAREN
	RPAREN
	LBRACE
	RBRACE
	COMMA
	SEMI
)

type token struct {
	typ    tokenType
	lexeme string
}

var keywords = map[string]tokenType{
	"int":    KW_INT,
	"if":     KW_IF,
	"else":   KW_ELSE,
	"while":  KW_WHILE,
	"return": KW_RETURN,
}

func isSpace(c byte) bool { return c == ' ' || (c >= '\t' && c <= '\r') }
func isAlpha(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isDigit(c byte) bool { return c >= '0' && c <= '9' }
func isAlnum(c byte) bool { return isAlpha(c) || isDigit(c) }

func tokenize(src string) ([]token, error) {
	out := []token{}
	i := 0

	for i < len(src) {
		c := src[i]
		var next byte = 0
		if i+1 < len(src) {
			next = src[i+1]
		}

		if isSpace(c) {
			i++
			continue
		}

		if isAlpha(c) || c == '_' {
			start := i

			for i < len(src) && (isAlnum(src[i]) || src[i] == '_') {
				i++
			}

			word := src[start:i]
			t, ok := keywords[word]
			if !ok {
				t = VAR
			}
			out = append(out, token{t, word})
			continue
		}

		if isDigit(c) {
			start := i

			for i < len(src) && isDigit(src[i]) {
				i++
			}

			if i < len(src) && (isAlpha(src[i]) || src[i] == '_') {
				return nil, fmt.Errorf("invalid indentifier starting with digit at %d", start)
			}

			out = append(out, token{INT_LIT, src[start:i]})
			continue
		}

		switch c {
		case '=':
			if next == '=' {
				out = append(out, token{REL_OP, "=="})
				i += 2
			} else {
				out = append(out, token{ASSIGN, "="})
				i += 1
			}
		case '<', '>':
			if next == '=' {
				out = append(out, token{REL_OP, string(c) + "="})
				i += 2
			} else {
				out = append(out, token{REL_OP, string(c)})
				i += 1
			}
		case '!':
			if next == '=' {
				out = append(out, token{REL_OP, "!="})
				i += 2
			} else {
				return nil, fmt.Errorf("unexpected '!' at %d", i)
			}

		case '+', '-', '*', '/', '%':
			out = append(out, token{ARITH_OP, string(c)})
			i++

		case '(':
			out = append(out, token{LPAREN, "("})
			i++
		case ')':
			out = append(out, token{RPAREN, ")"})
			i++
		case '{':
			out = append(out, token{LBRACE, "{"})
			i++
		case '}':
			out = append(out, token{RBRACE, "}"})
			i++
		case ',':
			out = append(out, token{COMMA, ","})
			i++
		case ';':
			out = append(out, token{SEMI, ";"})
			i++

		default:
			return nil, fmt.Errorf("unknown char '%c' at %d", c, i)
		}
	}
	return out, nil
}

func tokenName(t tokenType) string {
	switch t {
	case KW_INT:
		return "KW_INT"
	case KW_IF:
		return "KW_IF"
	case KW_ELSE:
		return "KW_ELSE"
	case KW_WHILE:
		return "KW_WHILE"
	case KW_RETURN:
		return "KW_RETURN"
	case VAR:
		return "VAR"
	case INT_LIT:
		return "INT_LIT"
	case ASSIGN:
		return "ASSIGN"
	case REL_OP:
		return "REL_OP"
	case ARITH_OP:
		return "ARITH_OP"
	case LPAREN:
		return "LPAREN"
	case RPAREN:
		return "RPAREN"
	case LBRACE:
		return "LBRACE"
	case RBRACE:
		return "RBRACE"
	case COMMA:
		return "COMMA"
	case SEMI:
		return "SEMI"
	}
	return "?"
}