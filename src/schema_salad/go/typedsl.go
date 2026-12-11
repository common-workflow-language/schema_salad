package salad

import (
	"reflect"
	"strings"

	"go.yaml.in/yaml/v3"
)

type dslRules struct {
	refScope     int
	nestedArrays bool
}

func parseTypeDSL[T any](node *yaml.Node, ctx *parseContext, rules dslRules, inner loader[T]) (T, error) {
	var zero T
	node = resolveAlias(node)
	expanded := node
	var err error
	switch {
	case node.Kind == yaml.SequenceNode:
		expanded, err = expandTypes(node, ctx, rules)
	case node.ShortTag() == "!!str":
		expanded, err = expandType(node, node.Value, ctx, rules)
	}
	if err != nil {
		return zero, newError(node, ctx, err.Error())
	}
	return inner(expanded, ctx)
}

func expandTypes(node *yaml.Node, ctx *parseContext, rules dslRules) (*yaml.Node, error) {
	sequence := *node
	sequence.Content = nil
	for _, child := range node.Content {
		child = resolveAlias(child)
		if child.Kind != yaml.ScalarNode || child.ShortTag() != "!!str" {
			sequence.Content = append(sequence.Content, child)
			continue
		}
		expanded, err := expandType(child, child.Value, ctx, rules)
		if err != nil {
			return nil, err
		}
		alternates := []*yaml.Node{expanded}
		if expanded.Kind == yaml.SequenceNode {
			alternates = expanded.Content
		}
		for _, alternate := range alternates {
			sequence.Content = appendUnique(sequence.Content, alternate)
		}
	}
	return &sequence, nil
}

func expandType(position *yaml.Node, spelling string, ctx *parseContext, rules dslRules) (*yaml.Node, error) {
	name, optional := strings.CutSuffix(spelling, "?")
	expanded, err := expandArray(position, name, ctx, rules)
	if err != nil || !optional {
		return expanded, err
	}
	null := stringNode(position, "null")
	return sequenceNode(position, null, expanded), nil
}

func expandArray(position *yaml.Node, name string, ctx *parseContext, rules dslRules) (*yaml.Node, error) {
	rest, isArray := strings.CutSuffix(name, "[]")
	if !isArray {
		return expandTerm(position, name, ctx, rules)
	}
	var items *yaml.Node
	var err error
	switch {
	case rules.nestedArrays:
		items, err = expandType(position, rest, ctx, rules)
	case strings.HasSuffix(rest, "[]"):
		return stringNode(position, name), nil
	default:
		items, err = expandTerm(position, rest, ctx, rules)
	}
	if err != nil {
		return nil, err
	}
	array := *position
	array.Kind, array.Tag, array.Value, array.Style = yaml.MappingNode, "!!map", "", 0
	array.Content = []*yaml.Node{
		stringNode(position, "type"), stringNode(position, "array"),
		stringNode(position, "items"), items,
	}
	return &array, nil
}

func expandTerm(position *yaml.Node, name string, ctx *parseContext, rules dslRules) (*yaml.Node, error) {
	term, err := ctx.expand(name, expansion{vocabTerm: true, refScope: rules.refScope})
	if err != nil {
		return nil, err
	}
	return stringNode(position, term), nil
}

func sequenceNode(position *yaml.Node, content ...*yaml.Node) *yaml.Node {
	return &yaml.Node{
		Kind:    yaml.SequenceNode,
		Tag:     "!!seq",
		Content: content,
		Line:    position.Line,
		Column:  position.Column,
	}
}

func appendUnique(nodes []*yaml.Node, added *yaml.Node) []*yaml.Node {
	for _, node := range nodes {
		if sameValue(node, added) {
			return nodes
		}
	}
	return append(nodes, added)
}

func sameValue(first *yaml.Node, second *yaml.Node) bool {
	var left, right any
	if first.Decode(&left) != nil || second.Decode(&right) != nil {
		return false
	}
	return reflect.DeepEqual(left, right)
}
