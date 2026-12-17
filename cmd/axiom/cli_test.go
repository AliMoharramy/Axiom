package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/source"
)

type cliResult struct {
	stdout []byte
	stderr []byte
	code   int
}

func TestBuiltCLIEndToEnd(t *testing.T) {
	root := repositoryRoot(t)
	binary := filepath.Join(t.TempDir(), "axiom.exe")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", binary, "./cmd/axiom")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI executable: %v\n%s", err, output)
	}
	invoke := func(args ...string) cliResult {
		t.Helper()
		command := exec.Command(binary, args...)
		command.Dir = root
		var stdout, stderr bytes.Buffer
		command.Stdout = &stdout
		command.Stderr = &stderr
		err := command.Run()
		code := 0
		if err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatalf("run CLI %q: %v", args, err)
			}
			code = exit.ExitCode()
		}
		return cliResult{stdout: stdout.Bytes(), stderr: stderr.Bytes(), code: code}
	}

	t.Run("check prints one success line", func(t *testing.T) {
		got := invoke("check", filepath.Join("examples", "withdrawal.ax"))
		if got.code != 0 || string(got.stdout) != "OK\n" || len(got.stderr) != 0 {
			t.Fatalf("check result = %+v", got)
		}
	})

	stems := []string{
		"D01-review-missing",
		"D02-deny-identity",
		"D03-deny-amount",
		"D04-allow",
		"D05-review-first",
	}
	var repeatedD04 []byte
	for _, stem := range stems {
		stem := stem
		t.Run(stem+" JSON result", func(t *testing.T) {
			input := filepath.Join("examples", "fixtures", stem+".json")
			got := invoke("run", filepath.Join("examples", "withdrawal.ax"), "--decision", "withdrawal", "--input", input, "--json")
			if got.code != 0 || len(got.stderr) != 0 {
				t.Fatalf("run %s result = %+v", stem, got)
			}
			if !bytes.HasSuffix(got.stdout, []byte("\n")) || bytes.Count(got.stdout, []byte("\n")) != 1 {
				t.Fatalf("JSON output must be exactly one newline-terminated result: %q", got.stdout)
			}
			actual := decodeOneJSON(t, got.stdout)
			wantBytes, err := os.ReadFile(filepath.Join(root, "examples", "expected", stem+".json"))
			if err != nil {
				t.Fatal(err)
			}
			want := decodeOneJSON(t, wantBytes)
			if !reflect.DeepEqual(actual, want) {
				t.Fatalf("result for %s does not match expected JSON\nactual: %#v\nexpected: %#v", stem, actual, want)
			}
			if stem == "D04-allow" {
				repeatedD04 = append([]byte(nil), got.stdout...)
			}
		})
	}

	t.Run("repeatable output and human result", func(t *testing.T) {
		args := []string{"run", filepath.Join("examples", "withdrawal.ax"), "--decision", "withdrawal", "--input", filepath.Join("examples", "fixtures", "D04-allow.json"), "--json"}
		got := invoke(args...)
		if !bytes.Equal(got.stdout, repeatedD04) || got.code != 0 || len(got.stderr) != 0 {
			t.Fatalf("repeated D04 output differs: %+v", got)
		}
		got = invoke(args[:len(args)-1]...)
		if got.code != 0 || string(got.stdout) != "allow: Decision requirements satisfied\n" || len(got.stderr) != 0 {
			t.Fatalf("human-readable output = %+v", got)
		}
	})

	t.Run("human reason is kept on one line", func(t *testing.T) {
		sourceFile := filepath.Join(t.TempDir(), "line-reason.ax")
		program := `decision d() { otherwise { allow because "first\nsecond"; } }`
		if err := os.WriteFile(sourceFile, []byte(program), 0o600); err != nil {
			t.Fatal(err)
		}
		got := invoke("run", sourceFile, "--decision", "d", "--input", filepath.Join("examples", "fixtures", "empty.json"))
		if got.code != 0 || string(got.stdout) != `allow: first\nsecond`+"\n" || len(got.stderr) != 0 {
			t.Fatalf("escaped human reason = %+v", got)
		}
	})

	t.Run("AX303 check error uses exit 3", func(t *testing.T) {
		got := invoke("check", filepath.Join("examples", "invalid", "unchecked-evidence.ax"))
		if got.code != 3 || len(got.stdout) != 0 || !bytes.Contains(got.stderr, []byte("AX303")) {
			t.Fatalf("AX303 result = %+v", got)
		}
	})

	t.Run("JSON mode structures frontend diagnostics", func(t *testing.T) {
		got := invoke("run", filepath.Join("examples", "invalid", "unchecked-evidence.ax"), "--decision", "invalid", "--input", filepath.Join("examples", "fixtures", "empty.json"), "--json")
		assertJSONDiagnostic(t, got, 3, diagnostic.EvidenceError)
	})

	t.Run("AX402 duplicate JSON emits one structured diagnostic", func(t *testing.T) {
		got := invoke("run", filepath.Join("examples", "withdrawal.ax"), "--decision", "withdrawal", "--input", filepath.Join("examples", "fixtures", "invalid-duplicate.json"), "--json")
		assertJSONDiagnostic(t, got, 2, diagnostic.HostInputError)
		if bytes.Contains(got.stderr, []byte("amount\":200")) {
			t.Fatalf("diagnostic exposed fixture content: %s", got.stderr)
		}
	})

	t.Run("AX501 arithmetic emits exit 4", func(t *testing.T) {
		got := invoke("run", filepath.Join("examples", "invalid", "arithmetic.ax"), "--decision", "invalid", "--input", filepath.Join("examples", "fixtures", "empty.json"), "--json")
		assertJSONDiagnostic(t, got, 4, diagnostic.ArithmeticError)
	})

	t.Run("unknown decision emits AX401 and exit 2", func(t *testing.T) {
		got := invoke("run", filepath.Join("examples", "withdrawal.ax"), "--decision", "missing", "--input", filepath.Join("examples", "fixtures", "D04-allow.json"), "--json")
		assertJSONDiagnostic(t, got, 2, diagnostic.LookupError)
	})

	t.Run("missing files and arguments use exit 2", func(t *testing.T) {
		for _, args := range [][]string{
			{"check", filepath.Join("examples", "missing.ax")},
			{"run", filepath.Join("examples", "withdrawal.ax"), "--decision", "withdrawal", "--input", filepath.Join("examples", "missing.json"), "--json"},
			{},
			{"check"},
			{"run", filepath.Join("examples", "withdrawal.ax"), "--decision", "withdrawal", "--json"},
			{"unknown"},
		} {
			got := invoke(args...)
			if got.code != 2 || len(got.stdout) != 0 || !bytes.Contains(got.stderr, []byte("AX401")) {
				t.Errorf("arguments %q returned %+v", args, got)
			}
		}
		jsonUsage := invoke("run", "--json")
		assertJSONDiagnostic(t, jsonUsage, 2, diagnostic.LookupError)
	})

	t.Run("source and input reads stay bounded", func(t *testing.T) {
		temp := t.TempDir()
		largeSource := filepath.Join(temp, "large.ax")
		if err := os.WriteFile(largeSource, []byte(strings.Repeat(" ", source.MaxSourceBytes+1)), 0o600); err != nil {
			t.Fatal(err)
		}
		got := invoke("check", largeSource)
		if got.code != 3 || len(got.stdout) != 0 || !bytes.Contains(got.stderr, []byte(diagnostic.LimitError)) {
			t.Fatalf("oversized source result = %+v", got)
		}

		largeInput := filepath.Join(temp, "large.json")
		if err := os.WriteFile(largeInput, []byte(strings.Repeat(" ", source.MaxSourceBytes+1)), 0o600); err != nil {
			t.Fatal(err)
		}
		got = invoke("run", filepath.Join("examples", "withdrawal.ax"), "--decision", "withdrawal", "--input", largeInput, "--json")
		assertJSONDiagnostic(t, got, 2, diagnostic.HostInputError)

		nestedInput := filepath.Join(temp, "nested.json")
		nested := `{"amount":` + strings.Repeat("[", 16) + `0` + strings.Repeat("]", 16) + `,"identity":{"state":"unknown","reason":"missing"}}`
		if err := os.WriteFile(nestedInput, []byte(nested), 0o600); err != nil {
			t.Fatal(err)
		}
		got = invoke("run", filepath.Join("examples", "withdrawal.ax"), "--decision", "withdrawal", "--input", nestedInput, "--json")
		assertJSONDiagnostic(t, got, 2, diagnostic.HostInputError)
	})

	t.Run("evaluation step limit uses exit 4", func(t *testing.T) {
		input := filepath.Join(t.TempDir(), "many-calls.ax")
		var program strings.Builder
		for level := 0; level < 8; level++ {
			fmt.Fprintf(&program, "fn f%d() -> Bool { return ", level)
			child := fmt.Sprintf("f%d()", level+1)
			program.WriteString(strings.TrimSuffix(strings.Repeat(child+" && ", 4), " && "))
			program.WriteString("; }\n")
		}
		program.WriteString(`fn f8() -> Bool { return true; }` + "\n")
		program.WriteString(`decision d() { when f0() { allow because "too many steps"; } otherwise { deny because "fallback"; } }`)
		if err := os.WriteFile(input, []byte(program.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		got := invoke("run", input, "--decision", "d", "--input", filepath.Join("examples", "fixtures", "empty.json"), "--json")
		assertJSONDiagnostic(t, got, 4, diagnostic.EvaluationLimitError)
	})
}

func assertJSONDiagnostic(t *testing.T, got cliResult, wantExit int, wantCode string) {
	t.Helper()
	if got.code != wantExit || len(got.stdout) != 0 {
		t.Fatalf("diagnostic exit/stdout = %d/%q, want %d/empty", got.code, got.stdout, wantExit)
	}
	if !bytes.HasSuffix(got.stderr, []byte("\n")) || bytes.Count(got.stderr, []byte("\n")) != 1 {
		t.Fatalf("stderr must contain one newline-terminated diagnostic: %q", got.stderr)
	}
	var diagnosticValue diagnostic.Diagnostic
	decodeOneInto(t, got.stderr, &diagnosticValue)
	if diagnosticValue.Code != wantCode {
		t.Fatalf("diagnostic code = %s, want %s: %s", diagnosticValue.Code, wantCode, got.stderr)
	}
}

func decodeOneJSON(t *testing.T, raw []byte) any {
	t.Helper()
	var value any
	decodeOneInto(t, raw, &value)
	return value
}

func decodeOneInto(t *testing.T, raw []byte, target any) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if err := decoder.Decode(target); err != nil {
		t.Fatalf("decode JSON %q: %v", raw, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		t.Fatalf("expected exactly one JSON document, trailing decode error = %v", err)
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}
