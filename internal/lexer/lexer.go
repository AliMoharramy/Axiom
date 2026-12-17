package lexer

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/token"
)

func Lex(file *source.File) ([]token.Token, error) {
	if file.Len() > source.MaxSourceBytes {
		start := source.MaxSourceBytes
		return nil, diagnostic.At(diagnostic.LimitError, "source exceeds the 65536-byte limit", file.Span(start, start+1))
	}
	if offset, ok := invalidUTF8Offset(file.Text()); !ok {
		return nil, diagnostic.At(diagnostic.LexicalError, "source is not valid UTF-8", file.Span(offset, offset+1))
	}

	scanner := &scanner{file: file, text: file.Text()}
	for !scanner.atEnd() {
		scanner.start = scanner.current
		if err := scanner.scanToken(); err != nil {
			return nil, err
		}
	}
	eofSpan := file.Span(scanner.current, scanner.current)
	scanner.tokens = append(scanner.tokens, token.Token{Kind: token.EOF, Span: eofSpan})
	return scanner.tokens, nil
}

func invalidUTF8Offset(text string) (int, bool) {
	for offset := 0; offset < len(text); {
		r, size := utf8.DecodeRuneInString(text[offset:])
		if r == utf8.RuneError && size == 1 {
			return offset, false
		}
		offset += size
	}
	return 0, true
}

type scanner struct {
	file    *source.File
	text    string
	start   int
	current int
	tokens  []token.Token
}

func (s *scanner) scanToken() error {
	b := s.advance()
	switch b {
	case ' ', '\t', '\r', '\n':
		return nil
	case '/':
		if s.match('/') {
			for !s.atEnd() && s.peek() != '\n' {
				s.advance()
			}
			return nil
		}
		return s.add(token.Slash, nil)
	case '(':
		return s.add(token.LeftParen, nil)
	case ')':
		return s.add(token.RightParen, nil)
	case '{':
		return s.add(token.LeftBrace, nil)
	case '}':
		return s.add(token.RightBrace, nil)
	case ',':
		return s.add(token.Comma, nil)
	case ':':
		return s.add(token.Colon, nil)
	case ';':
		return s.add(token.Semicolon, nil)
	case '.':
		return s.add(token.Dot, nil)
	case '+':
		return s.add(token.Plus, nil)
	case '*':
		return s.add(token.Star, nil)
	case '-':
		if s.match('>') {
			return s.add(token.Arrow, nil)
		}
		return s.add(token.Minus, nil)
	case '!':
		if s.match('=') {
			return s.add(token.NotEqual, nil)
		}
		return s.add(token.Bang, nil)
	case '=':
		if s.match('=') {
			return s.add(token.Equal, nil)
		}
		return s.add(token.Assign, nil)
	case '<':
		if s.match('=') {
			return s.add(token.LessEqual, nil)
		}
		return s.add(token.Less, nil)
	case '>':
		if s.match('=') {
			return s.add(token.GreaterEqual, nil)
		}
		return s.add(token.Greater, nil)
	case '&':
		if s.match('&') {
			return s.add(token.And, nil)
		}
		return s.lexicalError("unsupported character", s.start, s.current)
	case '|':
		if s.match('|') {
			return s.add(token.Or, nil)
		}
		return s.lexicalError("unsupported character", s.start, s.current)
	case '"':
		value, err := s.scanString()
		if err != nil {
			return err
		}
		return s.add(token.String, value)
	default:
		if isDigit(b) {
			return s.scanInteger()
		}
		if isIdentifierStart(b) {
			for isIdentifierPart(s.peek()) {
				s.advance()
			}
			word := s.text[s.start:s.current]
			kind, ok := token.Keyword(word)
			if !ok {
				kind = token.Identifier
			}
			return s.add(kind, nil)
		}
		if b >= utf8.RuneSelf {
			_, size := utf8.DecodeRuneInString(s.text[s.start:])
			if size > 1 {
				s.current = s.start + size
			}
		}
		return s.lexicalError("unsupported character", s.start, s.current)
	}
}

func (s *scanner) scanInteger() error {
	for isDigit(s.peek()) {
		s.advance()
	}
	value, err := strconv.ParseInt(s.text[s.start:s.current], 10, 64)
	if err != nil {
		return s.lexicalError("integer literal is out of range", s.start, s.current)
	}
	return s.add(token.Integer, value)
}

func (s *scanner) scanString() (string, error) {
	var decoded strings.Builder
	for !s.atEnd() {
		offset := s.current
		b := s.advance()
		switch b {
		case '"':
			if decoded.Len() > source.MaxDecodedTextBytes {
				return "", diagnostic.At(diagnostic.LimitError, "decoded text exceeds the 4096-byte limit", s.file.Span(s.start, s.current))
			}
			return decoded.String(), nil
		case '\\':
			if s.atEnd() {
				return "", s.lexicalError("unterminated string escape", offset, s.current)
			}
			escape := s.advance()
			switch escape {
			case '"':
				decoded.WriteByte('"')
			case '\\':
				decoded.WriteByte('\\')
			case 'n':
				decoded.WriteByte('\n')
			case 'r':
				decoded.WriteByte('\r')
			case 't':
				decoded.WriteByte('\t')
			default:
				return "", s.lexicalError("invalid string escape", offset, s.current)
			}
		default:
			if b < 0x20 {
				return "", s.lexicalError("raw control character in string", offset, s.current)
			}
			if b < utf8.RuneSelf {
				decoded.WriteByte(b)
			} else {
				_, size := utf8.DecodeRuneInString(s.text[offset:])
				decoded.WriteString(s.text[offset : offset+size])
				s.current = offset + size
			}
		}
		if decoded.Len() > source.MaxDecodedTextBytes {
			return "", diagnostic.At(diagnostic.LimitError, "decoded text exceeds the 4096-byte limit", s.file.Span(s.start, s.current))
		}
	}
	return "", s.lexicalError("unterminated string", s.start, s.current)
}

func (s *scanner) add(kind token.Kind, literal any) error {
	if len(s.tokens) >= source.MaxTokens {
		return diagnostic.At(diagnostic.LimitError, "source exceeds the 16384-token limit", s.file.Span(s.start, s.current))
	}
	s.tokens = append(s.tokens, token.Token{
		Kind:    kind,
		Lexeme:  s.text[s.start:s.current],
		Literal: literal,
		Span:    s.file.Span(s.start, s.current),
	})
	return nil
}

func (s *scanner) lexicalError(message string, start, end int) error {
	return diagnostic.At(diagnostic.LexicalError, message, s.file.Span(start, end))
}

func (s *scanner) atEnd() bool { return s.current >= len(s.text) }

func (s *scanner) advance() byte {
	value := s.text[s.current]
	s.current++
	return value
}

func (s *scanner) peek() byte {
	if s.atEnd() {
		return 0
	}
	return s.text[s.current]
}

func (s *scanner) match(want byte) bool {
	if s.atEnd() || s.text[s.current] != want {
		return false
	}
	s.current++
	return true
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func isIdentifierStart(b byte) bool {
	return b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func isIdentifierPart(b byte) bool { return isIdentifierStart(b) || isDigit(b) }
