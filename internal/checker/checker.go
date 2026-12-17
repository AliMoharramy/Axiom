// Package checker validates parsed Axiom programs without evaluating them.
package checker

import (
	"github.com/AliMoharramy/Axiom/internal/ast"
	"github.com/AliMoharramy/Axiom/internal/diagnostic"
	"github.com/AliMoharramy/Axiom/internal/source"
)

type CheckedProgram struct {
	program *ast.Program
	seal    *struct{}
}

var checkedProgramSeal = &struct{}{}

// IsChecked reports whether Check created this value successfully. The zero
// value is deliberately not a checked program.
func (p *CheckedProgram) IsChecked() bool {
	return p != nil && p.seal == checkedProgramSeal && p.program != nil
}

// Program returns a defensive syntax-tree copy. Mutating it cannot change the
// checked representation held by this value.
func (p *CheckedProgram) Program() *ast.Program {
	if !p.IsChecked() {
		return nil
	}
	return cloneProgram(p.program)
}

type valueType struct {
	kind    ast.TypeKind
	element ast.TypeKind
}

func (t valueType) equal(other valueType) bool {
	return t.kind == other.kind && t.element == other.element
}

func scalarType(kind ast.TypeKind) bool {
	switch kind {
	case ast.IntType, ast.BoolType, ast.TextType:
		return true
	default:
		return false
	}
}

func typeFromAST(typ ast.Type) (valueType, bool) {
	switch typ.Kind {
	case ast.IntType, ast.BoolType, ast.TextType, ast.UnitType:
		if typ.Element != nil {
			return valueType{}, false
		}
		return valueType{kind: typ.Kind}, true
	case ast.EvidenceType:
		if typ.Element == nil || !scalarType(typ.Element.Kind) || typ.Element.Element != nil {
			return valueType{}, false
		}
		return valueType{kind: ast.EvidenceType, element: typ.Element.Kind}, true
	default:
		return valueType{}, false
	}
}

type declarationKind uint8

const (
	functionDeclaration declarationKind = iota + 1
	decisionDeclaration
)

type signature struct {
	kind       declarationKind
	parameters []valueType
	result     valueType
}

type checker struct {
	globals         map[string]signature
	functionNames   []string
	callEdges       map[string][]callEdge
	currentFunction string
}

type callEdge struct {
	target string
	span   source.Span
}

// Check validates a complete parsed syntax tree and returns a sealed checked
// representation. It visits declarations and branches in source order.
func Check(program *ast.Program) (*CheckedProgram, error) {
	if err := validateAST(program); err != nil {
		return nil, err
	}
	c := &checker{
		globals:       make(map[string]signature, len(program.Declarations)),
		callEdges:     make(map[string][]callEdge),
		functionNames: make([]string, 0),
	}
	if err := c.collectSignatures(program); err != nil {
		return nil, err
	}
	for _, declaration := range program.Declarations {
		switch node := declaration.(type) {
		case *ast.FunctionDecl:
			if err := c.checkFunction(node); err != nil {
				return nil, err
			}
		case *ast.DecisionDecl:
			if err := c.checkDecision(node); err != nil {
				return nil, err
			}
		}
	}
	if err := c.rejectRecursion(); err != nil {
		return nil, err
	}
	return &CheckedProgram{program: cloneProgram(program), seal: checkedProgramSeal}, nil
}

func (c *checker) collectSignatures(program *ast.Program) error {
	for _, declaration := range program.Declarations {
		var name string
		var nameSpan source.Span
		var kind declarationKind
		switch node := declaration.(type) {
		case *ast.FunctionDecl:
			name, nameSpan, kind = node.Name, node.NameSpan, functionDeclaration
		case *ast.DecisionDecl:
			name, nameSpan, kind = node.Name, node.NameSpan, decisionDeclaration
		default:
			return diagnostic.At(diagnostic.TypeError, "invalid declaration", declaration.SourceSpan())
		}
		if _, exists := c.globals[name]; exists {
			return diagnostic.At(diagnostic.NameError, "duplicate global declaration", nameSpan)
		}
		c.globals[name] = signature{kind: kind}
	}

	for _, declaration := range program.Declarations {
		var name string
		var parameters []ast.Parameter
		var result ast.Type
		switch node := declaration.(type) {
		case *ast.FunctionDecl:
			name, parameters, result = node.Name, node.Parameters, node.Result
			if len(parameters) > source.MaxParameters {
				return diagnostic.At(diagnostic.LimitError, "declaration exceeds the 32-parameter limit", node.NameSpan)
			}
		case *ast.DecisionDecl:
			name, parameters = node.Name, node.Parameters
			if len(parameters) > source.MaxParameters {
				return diagnostic.At(diagnostic.LimitError, "declaration exceeds the 32-parameter limit", node.NameSpan)
			}
		}
		seen := make(map[string]struct{}, len(parameters))
		types := make([]valueType, 0, len(parameters))
		for _, parameter := range parameters {
			if _, exists := seen[parameter.Name]; exists {
				return diagnostic.At(diagnostic.NameError, "duplicate parameter", parameter.Span)
			}
			seen[parameter.Name] = struct{}{}
			typ, ok := typeFromAST(parameter.Type)
			if !ok {
				return diagnostic.At(diagnostic.TypeError, "invalid parameter type", parameter.Type.Span)
			}
			if typ.kind == ast.UnitType {
				return diagnostic.At(diagnostic.TypeError, "Unit is not a valid parameter type", parameter.Type.Span)
			}
			types = append(types, typ)
		}
		info := c.globals[name]
		info.parameters = types
		if info.kind == functionDeclaration {
			typ, ok := typeFromAST(result)
			if !ok {
				return diagnostic.At(diagnostic.TypeError, "invalid function result type", result.Span)
			}
			info.result = typ
			c.functionNames = append(c.functionNames, name)
		}
		c.globals[name] = info
	}
	return nil
}

func (c *checker) rejectRecursion() error {
	const (
		unseen uint8 = iota
		visiting
		complete
	)
	colors := make(map[string]uint8, len(c.functionNames))
	var visit func(string) error
	visit = func(name string) error {
		colors[name] = visiting
		for _, edge := range c.callEdges[name] {
			switch colors[edge.target] {
			case visiting:
				return diagnostic.At(diagnostic.FlowError, "recursive function call cycle", edge.span)
			case unseen:
				if err := visit(edge.target); err != nil {
					return err
				}
			}
		}
		colors[name] = complete
		return nil
	}
	for _, name := range c.functionNames {
		if colors[name] == unseen {
			if err := visit(name); err != nil {
				return err
			}
		}
	}
	return nil
}
