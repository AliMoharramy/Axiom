// Command axiom checks and evaluates Axiom v0.1 programs.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/AliMoharramy/Axiom/internal/checker"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/eval"
	"github.com/AliMoharramy/Axiom/internal/host"
	"github.com/AliMoharramy/Axiom/internal/parser"
	"github.com/AliMoharramy/Axiom/internal/source"
	"github.com/AliMoharramy/Axiom/internal/trace"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type runOptions struct {
	sourcePath string
	decision   string
	inputPath  string
	jsonOutput bool
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return fail(stderr, usageError(), false)
	}
	switch args[0] {
	case "check":
		if len(args) != 2 || args[1] == "" {
			return fail(stderr, usageError(), false)
		}
		_, err := loadCheckedProgram(args[1])
		if err != nil {
			return fail(stderr, diagnosticFor(err), false)
		}
		if _, err := io.WriteString(stdout, "OK\n"); err != nil {
			return fail(stderr, diagnostic.WithoutSpan(diagnostic.RuntimeInvariantError, "cannot write command output"), false)
		}
		return 0
	case "run":
		jsonMode := hasJSONFlag(args[1:])
		options, usage := parseRunOptions(args[1:])
		if usage != nil {
			return fail(stderr, usage, jsonMode)
		}
		program, err := loadCheckedProgram(options.sourcePath)
		if err != nil {
			return fail(stderr, diagnosticFor(err), options.jsonOutput)
		}
		input, err := readBounded(options.inputPath, source.MaxSourceBytes)
		if err != nil {
			return fail(stderr, diagnostic.WithoutSpan(diagnostic.LookupError, "cannot read input file"), options.jsonOutput)
		}
		values, err := host.Decode(program, options.decision, input)
		if err != nil {
			return fail(stderr, diagnosticFor(err), options.jsonOutput)
		}
		result, err := eval.Evaluate(program, options.decision, values)
		if err != nil {
			return fail(stderr, diagnosticFor(err), options.jsonOutput)
		}
		var output []byte
		if options.jsonOutput {
			output, err = trace.Marshal(*result)
			if err == nil {
				output = append(output, '\n')
			}
		} else {
			reason := strings.NewReplacer("\r", `\r`, "\n", `\n`, "\t", `\t`).Replace(result.Reason)
			output = []byte(fmt.Sprintf("%s: %s\n", result.Outcome, reason))
		}
		if err != nil {
			return fail(stderr, diagnostic.WithoutSpan(diagnostic.RuntimeInvariantError, "cannot encode decision result"), options.jsonOutput)
		}
		if _, err := stdout.Write(output); err != nil {
			return fail(stderr, diagnostic.WithoutSpan(diagnostic.RuntimeInvariantError, "cannot write command output"), options.jsonOutput)
		}
		return 0
	default:
		return fail(stderr, usageError(), false)
	}
}

func parseRunOptions(args []string) (runOptions, *diagnostic.Diagnostic) {
	if len(args) == 0 || args[0] == "" {
		return runOptions{}, usageError()
	}
	options := runOptions{sourcePath: args[0]}
	seenDecision, seenInput, seenJSON := false, false, false
	for index := 1; index < len(args); index++ {
		switch args[index] {
		case "--decision":
			if seenDecision || index+1 == len(args) || args[index+1] == "" {
				return runOptions{}, usageError()
			}
			seenDecision = true
			index++
			options.decision = args[index]
		case "--input":
			if seenInput || index+1 == len(args) || args[index+1] == "" {
				return runOptions{}, usageError()
			}
			seenInput = true
			index++
			options.inputPath = args[index]
		case "--json":
			if seenJSON {
				return runOptions{}, usageError()
			}
			seenJSON = true
			options.jsonOutput = true
		default:
			return runOptions{}, usageError()
		}
	}
	if !seenDecision || !seenInput {
		return runOptions{}, usageError()
	}
	return options, nil
}

func hasJSONFlag(args []string) bool {
	for _, argument := range args {
		if argument == "--json" {
			return true
		}
	}
	return false
}

func loadCheckedProgram(path string) (*checker.CheckedProgram, error) {
	data, err := readBounded(path, source.MaxSourceBytes)
	if err != nil {
		return nil, diagnostic.WithoutSpan(diagnostic.LookupError, "cannot read source file")
	}
	parsed, err := parser.Parse(source.New(filepath.Base(path), string(data)))
	if err != nil {
		return nil, err
	}
	checked, err := checker.Check(parsed)
	if err != nil {
		return nil, err
	}
	return checked, nil
}

func readBounded(path string, limit int) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	closeErr := file.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return data, nil
}

func diagnosticFor(err error) *diagnostic.Diagnostic {
	var result *diagnostic.Diagnostic
	if errors.As(err, &result) && result != nil {
		return result
	}
	return diagnostic.WithoutSpan(diagnostic.RuntimeInvariantError, "runtime failed")
}

func fail(stderr io.Writer, problem *diagnostic.Diagnostic, jsonMode bool) int {
	if problem == nil {
		problem = diagnostic.WithoutSpan(diagnostic.RuntimeInvariantError, "runtime failed")
	}
	if jsonMode {
		data, err := json.Marshal(problem)
		if err == nil {
			_, _ = stderr.Write(append(data, '\n'))
			return exitCode(problem.Code)
		}
	}
	_, _ = fmt.Fprintln(stderr, problem.Error())
	return exitCode(problem.Code)
}

func exitCode(code string) int {
	switch code {
	case diagnostic.LookupError, diagnostic.HostInputError:
		return 2
	case diagnostic.LexicalError, diagnostic.SyntaxError, diagnostic.TypeError,
		diagnostic.NameError, diagnostic.EvidenceError, diagnostic.FlowError,
		diagnostic.ReasonError, diagnostic.LimitError:
		return 3
	case diagnostic.ArithmeticError, diagnostic.RuntimeInvariantError, diagnostic.EvaluationLimitError:
		return 4
	default:
		return 4
	}
}

func usageError() *diagnostic.Diagnostic {
	return diagnostic.WithoutSpan(diagnostic.LookupError, "usage: axiom check FILE | axiom run FILE --decision NAME --input FILE [--json]")
}
