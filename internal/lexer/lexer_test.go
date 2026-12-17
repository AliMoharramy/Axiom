package lexer

import (
	"errors"
	"strings"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/token"
)

func TestLexerRecognizesValidTokensAndLongestOperators(t *testing.T) {
	tokens := lexOK(t, "fn f() -> Int { return a<=b && c!=d || !false; }")
	want := []token.Kind{
		token.KeywordFn, token.Identifier, token.LeftParen, token.RightParen, token.Arrow,
		token.KeywordInt, token.LeftBrace, token.KeywordReturn, token.Identifier, token.LessEqual,
		token.Identifier, token.And, token.Identifier, token.NotEqual, token.Identifier, token.Or,
		token.Bang, token.KeywordFalse, token.Semicolon, token.RightBrace, token.EOF,
	}
	if len(tokens) != len(want) {
		t.Fatalf("got %d tokens, want %d", len(tokens), len(want))
	}
	for i := range want {
		if tokens[i].Kind != want[i] {
			t.Errorf("token %d kind = %s, want %s", i, tokens[i].Kind, want[i])
		}
	}
}

func TestStringEscapesAndSourceSpan(t *testing.T) {
	input := string([]byte{34, 97, 92, 34, 98, 92, 92, 99, 92, 110, 92, 114, 92, 116, 195, 169, 34})
	tokens := lexOK(t, input)
	if len(tokens) != 2 || tokens[0].Kind != token.String {
		t.Fatalf("unexpected tokens: %#v", tokens)
	}
	want := "a\"b\\c\n\r\té"
	if got := tokens[0].Literal; got != want {
		t.Fatalf("decoded string = %#v, want %#v", got, want)
	}
	if tokens[0].Span != (source.Span{Start: 0, End: len(input), Line: 1, Column: 1}) {
		t.Fatalf("string span = %+v", tokens[0].Span)
	}
}

func TestIntegerBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr string
	}{
		{name: "maximum signed literal", input: "9223372036854775807", want: 9223372036854775807},
		{name: "leading zeros", input: "00042", want: 42},
		{name: "out of range", input: "9223372036854775808", wantErr: diagnostic.LexicalError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tokens, err := Lex(source.New("test.ax", test.input))
			if test.wantErr != "" {
				assertDiagnostic(t, err, test.wantErr)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := tokens[0].Literal; got != test.want {
				t.Fatalf("integer literal = %#v, want %d", got, test.want)
			}
		})
	}
}

func TestReservedKeywordsAreNotIdentifiers(t *testing.T) {
	words := []string{
		"fn", "decision", "let", "return", "if", "else", "when", "otherwise",
		"allow", "deny", "review", "because", "is", "unknown", "true", "false",
		"Int", "Bool", "Text", "Unit", "Evidence", "value",
	}
	tokens := lexOK(t, strings.Join(words, " "))
	for i, word := range words {
		if tokens[i].Kind == token.Identifier || tokens[i].Lexeme != word {
			t.Errorf("%q token = %+v", word, tokens[i])
		}
	}
	for _, word := range []string{"decisionary", "Value", "evidence", "_private"} {
		tokens := lexOK(t, word)
		if tokens[0].Kind != token.Identifier {
			t.Errorf("%q should be an identifier, got %s", word, tokens[0].Kind)
		}
	}
}

func TestLexerRejectsMalformedAndUnsupportedSource(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "invalid escape", input: "\"bad\\q\""},
		{name: "unsupported unicode escape", input: "\"\\u1234\""},
		{name: "unterminated string", input: "\"open"},
		{name: "raw control", input: string([]byte{34, 97, 1, 98, 34})},
		{name: "unsupported character", input: "☃"},
		{name: "byte order mark", input: string([]byte{239, 187, 191, 102, 110})},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Lex(source.New("bad.ax", test.input))
			assertDiagnostic(t, err, diagnostic.LexicalError)
		})
	}
	invalid := string([]byte{'"', 0xff, '"'})
	_, err := Lex(source.New("invalid-utf8.ax", invalid))
	assertDiagnostic(t, err, diagnostic.LexicalError)
}

func TestLineAndByteColumnSpans(t *testing.T) {
	tokens := lexOK(t, "//é\nname")
	name := tokens[0]
	if name.Span.Start != 5 || name.Span.End != 9 || name.Span.Line != 2 || name.Span.Column != 1 {
		t.Fatalf("name span = %+v", name.Span)
	}
}

func TestFrontendLimits(t *testing.T) {
	t.Run("source byte boundary", func(t *testing.T) {
		if _, err := Lex(source.New("max.ax", "//"+strings.Repeat("x", source.MaxSourceBytes-2))); err != nil {
			t.Fatalf("exact source limit rejected: %v", err)
		}
		_, err := Lex(source.New("large.ax", strings.Repeat("x", source.MaxSourceBytes+1)))
		assertDiagnostic(t, err, diagnostic.LimitError)
	})
	t.Run("token boundary", func(t *testing.T) {
		exact := strings.TrimSpace(strings.Repeat("x ", source.MaxTokens))
		tokens, err := Lex(source.New("max.ax", exact))
		if err != nil {
			t.Fatalf("exact token limit rejected: %v", err)
		}
		if len(tokens)-1 != source.MaxTokens {
			t.Fatalf("got %d non-EOF tokens", len(tokens)-1)
		}
		_, err = Lex(source.New("large.ax", exact+" x"))
		assertDiagnostic(t, err, diagnostic.LimitError)
	})
	t.Run("decoded text boundary", func(t *testing.T) {
		if _, err := Lex(source.New("max.ax", `"`+strings.Repeat("x", source.MaxDecodedTextBytes)+`"`)); err != nil {
			t.Fatalf("exact decoded text limit rejected: %v", err)
		}
		_, err := Lex(source.New("large.ax", `"`+strings.Repeat("x", source.MaxDecodedTextBytes+1)+`"`))
		assertDiagnostic(t, err, diagnostic.LimitError)
	})
}

func FuzzLexerDoesNotPanic(f *testing.F) {
	for _, seed := range []string{
		`fn f() -> Int { return 1; }`,
		`"unterminated`,
		`decision d() { otherwise { deny because "fallback"; } }`,
		string([]byte{0xff, 'x'}),
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > source.MaxSourceBytes+1 {
			t.Skip()
		}
		_, _ = Lex(source.New("fuzz.ax", string(input)))
	})
}

func lexOK(t *testing.T, input string) []token.Token {
	t.Helper()
	tokens, err := Lex(source.New("test.ax", input))
	if err != nil {
		t.Fatal(err)
	}
	return tokens
}

func assertDiagnostic(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s diagnostic", code)
	}
	var got *diagnostic.Diagnostic
	if !errors.As(err, &got) {
		t.Fatalf("error %T is not a diagnostic: %v", err, err)
	}
	if got.Code != code {
		t.Fatalf("diagnostic code = %s, want %s: %v", got.Code, code, err)
	}
}
