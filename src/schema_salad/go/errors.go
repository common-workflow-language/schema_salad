package salad

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ValidationError describes why part of a document is invalid.
type ValidationError struct {
	File    string
	Line    int
	Column  int
	Message string
	Causes  []error
	Record  string
}

// Error returns the position and message of the error and of its causes.
func (e *ValidationError) Error() string {
	text := fmt.Sprintf("%s:%d:%d: %s", e.File, e.Line, e.Column, e.Message)
	for _, cause := range e.Causes {
		text += "\n  " + strings.ReplaceAll(cause.Error(), "\n", "\n  ")
	}
	return text
}

// Unwrap returns the causes of the error.
func (e *ValidationError) Unwrap() []error {
	return e.Causes
}

func newError(node *yaml.Node, ctx *parseContext, message string, causes ...error) *ValidationError {
	return &ValidationError{
		File:    ctx.file,
		Line:    node.Line,
		Column:  node.Column,
		Message: message,
		Causes:  causes,
	}
}

func describe(node *yaml.Node) string {
	switch node.Kind {
	case yaml.MappingNode:
		return "object"
	case yaml.SequenceNode:
		return "array"
	}
	tag := strings.TrimPrefix(node.ShortTag(), "!!")
	if name, renamed := typeNames[tag]; renamed {
		return name
	}
	return tag
}

var typeNames = map[string]string{"timestamp": "str"}

func wrongType(node *yaml.Node, ctx *parseContext, valid string) error {
	message := "Value is a " + describe(node) + ", but valid type for this field is " + valid + "."
	return newError(node, ctx, message)
}
