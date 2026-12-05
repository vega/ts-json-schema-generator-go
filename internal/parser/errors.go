package parser

import (
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/scanner"
)

// UnknownNodeError reports an AST node no parser supports.
type UnknownNodeError struct {
	Node *ast.Node
}

func NewUnknownNodeError(node *ast.Node) *UnknownNodeError {
	return &UnknownNodeError{Node: node}
}

func (e *UnknownNodeError) Error() string {
	return "unknown node " + DescribeNode(e.Node)
}

// UnhandledError reports an unexpected failure while creating the type of a
// node, with that node's location (src/Error/Errors.ts).
type UnhandledError struct {
	Message string
	Node    *ast.Node
	Cause   error
	// stack is where a runtime panic happened: that is a bug, not a schema
	// diagnostic, so it stays debuggable from the error.
	stack []byte
}

func (e *UnhandledError) Error() string {
	message := fmt.Sprintf("%s %s: %v", e.Message, DescribeNode(e.Node), e.Cause)
	if e.stack != nil {
		message += "\n" + string(e.stack)
	}
	return message
}

func (e *UnhandledError) Unwrap() error {
	return e.Cause
}

// errNoDeclaration is the panic for a nil node, which a parser hands over when
// a symbol has no declaration to follow, as for an unresolved type reference.
// The reference fails on `undefined` there; ChainNodeParser reports it with
// the node it was parsing.
var errNoDeclaration = errors.New("no declaration found")

// unhandledErrorFrom ports UnhandledError.from: an error the generator raised
// on purpose passes through unchanged, and any other failure is wrapped with
// node. It is called with a recovered panic value.
func unhandledErrorFrom(message string, node *ast.Node, recovered any) any {
	switch r := recovered.(type) {
	case runtime.Error:
		return &UnhandledError{Message: message, Node: node, Cause: r, stack: debug.Stack()}
	case error:
		// Compared directly: errors.Is would also match an UnhandledError
		// that already wraps it, and wrap that again.
		if r != errNoDeclaration {
			return r
		}
		return &UnhandledError{Message: message, Node: node, Cause: r}
	default:
		return &UnhandledError{Message: message, Node: node, Cause: fmt.Errorf("%v", r)}
	}
}

// DescribeNode renders a node's kind and location for error messages. The
// location is where the node's first token starts (node.getStart() in the
// reference), as a 1-based line and column, with the column in UTF-16 code
// units as tsc counts it.
func DescribeNode(node *ast.Node) string {
	if node == nil {
		return "<nil>"
	}
	pos := ""
	if source := ast.GetSourceFileOfNode(node); source != nil && node.Pos() >= 0 {
		line, character := scanner.GetECMALineAndUTF16CharacterOfPosition(source, scanner.GetTokenPosOfNode(node, source, false))
		pos = fmt.Sprintf(" (%s:%d:%d)", source.FileName(), line+1, int(character)+1)
	}
	return fmt.Sprintf("kind=%v%s", node.Kind, pos)
}
