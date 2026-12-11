package salad

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

type ValidationError struct {
	File    string
	Line    int
	Column  int
	Message string
	Causes  []error
}

func (e *ValidationError) Error() string {
	text := fmt.Sprintf("%s:%d:%d: %s", e.File, e.Line, e.Column, e.Message)
	for _, cause := range e.Causes {
		text += "\n  " + strings.ReplaceAll(cause.Error(), "\n", "\n  ")
	}
	return text
}

func newError(node *yaml.Node, ctx *loadContext, message string, causes ...error) error {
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
		return "an object"
	case yaml.SequenceNode:
		return "an array"
	}
	return strings.TrimPrefix(node.ShortTag(), "!!")
}
